package dataarchive

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"sort"
	"strconv"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"sri-renuka-dairy-api/internal/config"
	"sri-renuka-dairy-api/internal/middleware"
	"sri-renuka-dairy-api/internal/modules/audit"
	"sri-renuka-dairy-api/internal/shared/constants"
	apperrors "sri-renuka-dairy-api/internal/shared/errors"
)

type Service struct {
	db    config.DatabaseConfig
	pool  *pgxpool.Pool
	audit *audit.Service
	mu    sync.Mutex
}

func NewService(pool *pgxpool.Pool, db config.DatabaseConfig, auditService *audit.Service) *Service {
	return &Service{pool: pool, db: db, audit: auditService}
}

type ArchiveResult struct {
	Filename string
	Body     io.ReadCloser
}

type manifest struct {
	Format          string            `json:"format"`
	Version         int               `json:"version"`
	CreatedAt       string            `json:"created_at"`
	GitCommit       string            `json:"git_commit"`
	Database        map[string]string `json:"database"`
	TableRowCounts  map[string]int64  `json:"table_row_counts"`
	UploadsIncluded bool              `json:"uploads_included"`
	UploadsPath     *string           `json:"uploads_path"`
	Restore         string            `json:"restore"`
	Source          string            `json:"source"`
}

func (s *Service) BuildArchive(ctx context.Context, actor middleware.Principal, requestID string) (*ArchiveResult, error) {
	if actor.Role != constants.RoleAdmin {
		return nil, apperrors.ErrPermissionDenied
	}
	if _, err := exec.LookPath("pg_dump"); err != nil {
		return nil, ErrArchiveUnavailable
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	stamp := time.Now().UTC().Format("20060102T150405Z")
	filename := fmt.Sprintf("sri-renuka-dairy_%s.tar.gz", stamp)
	createdAt := time.Now().UTC().Format(time.RFC3339)

	pr, pw := io.Pipe()
	go func() {
		err := s.streamArchive(ctx, pw, stamp, createdAt, actor, requestID)
		if err != nil {
			_ = pw.CloseWithError(err)
			return
		}
		_ = pw.Close()
	}()

	return &ArchiveResult{Filename: filename, Body: pr}, nil
}

func (s *Service) streamArchive(
	ctx context.Context,
	out io.Writer,
	stamp, createdAt string,
	actor middleware.Principal,
	requestID string,
) error {
	sqlBytes, err := s.runPGDump(ctx)
	if err != nil {
		return err
	}
	counts, err := s.tableCounts(ctx)
	if err != nil {
		return err
	}
	farmsTSV, err := s.farmsTSV(ctx)
	if err != nil {
		return err
	}

	manifestBytes, err := json.MarshalIndent(manifest{
		Format:          "sri-renuka-dairy-archive",
		Version:         1,
		CreatedAt:       createdAt,
		GitCommit:       "api",
		Database:        map[string]string{"name": s.db.Name, "dump_file": "snapshot/database.sql"},
		TableRowCounts:  counts,
		UploadsIncluded: false,
		UploadsPath:     nil,
		Restore:         "CONFIRM_RESTORE=yes make archive-restore ARCHIVE=<this-file.tar.gz>",
		Source:          "admin-ui",
	}, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal manifest: %w", err)
	}
	manifestBytes = append(manifestBytes, '\n')

	countsTSV := tableCountsTSV(counts)
	readme := fmt.Sprintf(`Sri Renuka Dairy — data snapshot (%s)

Contents:
  snapshot/manifest.json   — metadata and row counts
  snapshot/database.sql    — PostgreSQL plain dump
  snapshot/table-counts.tsv, snapshot/farms.tsv

Uploads are not included in UI archives. For receipts and herd images use: make archive-snapshot

Restore: docs/ARCHIVE.md
`, stamp)

	gz := gzip.NewWriter(out)
	defer gz.Close()
	tw := tar.NewWriter(gz)
	defer tw.Close()

	files := []struct {
		name string
		body []byte
	}{
		{"snapshot/manifest.json", manifestBytes},
		{"snapshot/database.sql", sqlBytes},
		{"snapshot/table-counts.tsv", []byte(countsTSV)},
		{"snapshot/farms.tsv", farmsTSV},
		{"snapshot/README.txt", []byte(readme)},
	}
	for _, file := range files {
		if err := writeTarFile(tw, file.name, file.body); err != nil {
			return err
		}
	}

	farmID := actor.FarmID
	userID := actor.UserID
	_ = s.audit.Record(ctx, audit.RecordInput{
		FarmID:       &farmID,
		UserID:       &userID,
		Module:       "dataarchive",
		Action:       "download_snapshot",
		ResourceType: "farm",
		ResourceID:   &farmID,
		UpdatedValues: map[string]any{
			"archive_stamp": stamp,
			"table_count":   len(counts),
		},
		Reason:    "Admin downloaded data archive",
		RequestID: requestID,
	})
	return nil
}

func writeTarFile(tw *tar.Writer, name string, body []byte) error {
	hdr := &tar.Header{
		Name:    name,
		Mode:    0o644,
		Size:    int64(len(body)),
		ModTime: time.Now().UTC(),
	}
	if err := tw.WriteHeader(hdr); err != nil {
		return err
	}
	_, err := io.Copy(tw, bytes.NewReader(body))
	return err
}

func (s *Service) runPGDump(ctx context.Context) ([]byte, error) {
	args := []string{
		"-h", s.db.Host,
		"-p", strconv.Itoa(s.db.Port),
		"-U", s.db.User,
		"-d", s.db.Name,
		"--no-owner",
		"--no-acl",
		"--format=plain",
	}
	cmd := exec.CommandContext(ctx, "pg_dump", args...)
	cmd.Env = append(os.Environ(),
		"PGPASSWORD="+s.db.Password,
		"PGSSLMODE="+s.db.SSLMode,
	)
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("pg_dump: %w", err)
	}
	return out, nil
}

func (s *Service) tableCounts(ctx context.Context) (map[string]int64, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT relname, n_live_tup::bigint
		FROM pg_stat_user_tables
		ORDER BY relname`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	counts := make(map[string]int64)
	for rows.Next() {
		var name string
		var n int64
		if err := rows.Scan(&name, &n); err != nil {
			return nil, err
		}
		counts[name] = n
	}
	return counts, rows.Err()
}

func (s *Service) farmsTSV(ctx context.Context) ([]byte, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT id, name, code, timezone, status
		FROM farms
		ORDER BY name
		LIMIT 20`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var buf bytes.Buffer
	for rows.Next() {
		var id uuid.UUID
		var name, code, timezone, status string
		if err := rows.Scan(&id, &name, &code, &timezone, &status); err != nil {
			return nil, err
		}
		fmt.Fprintf(&buf, "%s\t%s\t%s\t%s\t%s\n", id, name, code, timezone, status)
	}
	return buf.Bytes(), rows.Err()
}

func tableCountsTSV(counts map[string]int64) string {
	names := make([]string, 0, len(counts))
	for name := range counts {
		names = append(names, name)
	}
	sort.Strings(names)
	var buf bytes.Buffer
	for _, name := range names {
		fmt.Fprintf(&buf, "%s\t%d\n", name, counts[name])
	}
	return buf.String()
}
