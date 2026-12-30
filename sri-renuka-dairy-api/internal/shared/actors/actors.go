package actors

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"sri-renuka-dairy-api/internal/platform/database"
)

type Info struct {
	ID          uuid.UUID
	DisplayName string
	Username    string
	Role        string
}

type Response struct {
	ID          string `json:"id"`
	DisplayName string `json:"display_name"`
	Username    string `json:"username"`
	Role        string `json:"role"`
}

type Directory struct {
	pool *pgxpool.Pool
}

func NewDirectory(pool *pgxpool.Pool) *Directory {
	return &Directory{pool: pool}
}

func ToResponse(info *Info) *Response {
	if info == nil {
		return nil
	}
	return &Response{
		ID:          info.ID.String(),
		DisplayName: info.DisplayName,
		Username:    info.Username,
		Role:        info.Role,
	}
}

func (d *Directory) Load(ctx context.Context, ids []uuid.UUID) (map[uuid.UUID]Info, error) {
	found := make(map[uuid.UUID]Info)
	unique := uniqueIDs(ids)
	if d == nil || d.pool == nil || len(unique) == 0 {
		return found, nil
	}
	queryIDs := make([]string, 0, len(unique))
	for _, id := range unique {
		queryIDs = append(queryIDs, id.String())
	}
	rows, err := database.Conn(ctx, d.pool).Query(ctx, `
		SELECT u.id, u.display_name, u.username, COALESCE((
			SELECT r.name
			FROM user_roles ur
			INNER JOIN roles r ON r.id = ur.role_id
			WHERE ur.user_id = u.id
			ORDER BY r.name
			LIMIT 1
		), '')
		FROM users u
		WHERE u.id = ANY($1::uuid[])
	`, queryIDs)
	if err != nil {
		return nil, fmt.Errorf("load actors: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var info Info
		if err := rows.Scan(&info.ID, &info.DisplayName, &info.Username, &info.Role); err != nil {
			return nil, fmt.Errorf("scan actor: %w", err)
		}
		found[info.ID] = info
	}
	return found, rows.Err()
}

func Lookup(found map[uuid.UUID]Info, id uuid.UUID) *Info {
	info, ok := found[id]
	if !ok {
		return nil
	}
	copied := info
	return &copied
}

func LookupPtr(found map[uuid.UUID]Info, id *uuid.UUID) *Info {
	if id == nil {
		return nil
	}
	return Lookup(found, *id)
}

func uniqueIDs(ids []uuid.UUID) []uuid.UUID {
	seen := make(map[uuid.UUID]struct{}, len(ids))
	unique := make([]uuid.UUID, 0, len(ids))
	for _, id := range ids {
		if id == uuid.Nil {
			continue
		}
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		unique = append(unique, id)
	}
	return unique
}
