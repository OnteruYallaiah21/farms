package users

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"sri-renuka-dairy-api/internal/platform/database"
	"sri-renuka-dairy-api/internal/shared/pagination"
)

type PostgresRepository struct {
	pool *pgxpool.Pool
}

func NewPostgresRepository(pool *pgxpool.Pool) *PostgresRepository {
	return &PostgresRepository{pool: pool}
}

func (r *PostgresRepository) Create(ctx context.Context, user User) error {
	_, err := database.Conn(ctx, r.pool).Exec(ctx, `
		INSERT INTO users (
			id, farm_id, username, email, password_hash, display_name, phone, status, must_change_password,
			created_by, created_at, version
		) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12)
	`, user.ID, user.FarmID, user.Username, user.Email, user.PasswordHash, user.DisplayName, user.Phone, user.Status,
		user.MustChangePassword, user.CreatedBy, user.CreatedAt, user.Version)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			if pgErr.ConstraintName == "users_username_unique" {
				return ErrUsernameTaken
			}
			if pgErr.ConstraintName == "users_email_lower_unique_idx" {
				return ErrEmailTaken
			}
			return ErrUsernameTaken
		}
		return fmt.Errorf("insert user: %w", err)
	}
	return nil
}

func (r *PostgresRepository) AssignRole(ctx context.Context, userID, roleID uuid.UUID) error {
	_, err := database.Conn(ctx, r.pool).Exec(ctx, `
		INSERT INTO user_roles (user_id, role_id) VALUES ($1, $2)
	`, userID, roleID)
	if err != nil {
		return fmt.Errorf("assign role: %w", err)
	}
	return nil
}

func (r *PostgresRepository) ReplaceRole(ctx context.Context, userID, roleID uuid.UUID) error {
	if _, err := database.Conn(ctx, r.pool).Exec(ctx, `DELETE FROM user_roles WHERE user_id = $1`, userID); err != nil {
		return fmt.Errorf("clear role: %w", err)
	}
	return r.AssignRole(ctx, userID, roleID)
}

func (r *PostgresRepository) AddMembership(ctx context.Context, userID, farmID uuid.UUID) error {
	_, err := database.Conn(ctx, r.pool).Exec(ctx, `
		INSERT INTO user_farm_memberships (user_id, farm_id) VALUES ($1, $2)
		ON CONFLICT DO NOTHING
	`, userID, farmID)
	if err != nil {
		return fmt.Errorf("add farm membership: %w", err)
	}
	return nil
}

func (r *PostgresRepository) GetByID(ctx context.Context, farmID, userID uuid.UUID) (User, error) {
	return r.scanOne(ctx, userSelect+` WHERE u.farm_id = $1 AND u.id = $2`, farmID, userID)
}

func (r *PostgresRepository) GetByIDGlobal(ctx context.Context, userID uuid.UUID) (User, error) {
	return r.scanOne(ctx, userSelect+` WHERE u.id = $1`, userID)
}

func (r *PostgresRepository) GetByUsername(ctx context.Context, username string) (User, error) {
	return r.scanOne(ctx, userSelect+` WHERE u.username = $1`, username)
}

func (r *PostgresRepository) GetByLogin(ctx context.Context, login string) (User, error) {
	normalized := strings.TrimSpace(login)
	lower := strings.ToLower(normalized)
	return r.scanOne(ctx, userSelect+` WHERE u.username = $1 OR lower(u.email) = $2`, lower, lower)
}

func (r *PostgresRepository) List(ctx context.Context, farmID uuid.UUID, params pagination.Params) ([]User, int, error) {
	var total int
	if err := database.Conn(ctx, r.pool).QueryRow(ctx, `
		SELECT COUNT(*) FROM users WHERE farm_id = $1
	`, farmID).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count users: %w", err)
	}
	rows, err := database.Conn(ctx, r.pool).Query(ctx, userSelect+`
		WHERE u.farm_id = $1
		ORDER BY u.username
		LIMIT $2 OFFSET $3
	`, farmID, params.PageSize, params.Offset)
	if err != nil {
		return nil, 0, fmt.Errorf("list users: %w", err)
	}
	defer rows.Close()
	users := make([]User, 0)
	for rows.Next() {
		user, err := scanUser(rows)
		if err != nil {
			return nil, 0, err
		}
		users = append(users, user)
	}
	return users, total, rows.Err()
}

func (r *PostgresRepository) UpdatePassword(ctx context.Context, user User) error {
	tag, err := database.Conn(ctx, r.pool).Exec(ctx, `
		UPDATE users
		SET password_hash = $3, must_change_password = $4, updated_by = $5, updated_at = $6, version = version + 1
		WHERE id = $1 AND farm_id = $2 AND version = $7
	`, user.ID, user.FarmID, user.PasswordHash, user.MustChangePassword, user.UpdatedBy, user.UpdatedAt, user.Version)
	if err != nil {
		return fmt.Errorf("update password: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrStaleUserVersion
	}
	return nil
}

func (r *PostgresRepository) Update(ctx context.Context, user User) error {
	tag, err := database.Conn(ctx, r.pool).Exec(ctx, `
		UPDATE users
		SET display_name = $3, phone = $4, status = $5, updated_by = $6, updated_at = $7, version = version + 1
		WHERE id = $1 AND farm_id = $2 AND version = $8
	`, user.ID, user.FarmID, user.DisplayName, user.Phone, user.Status, user.UpdatedBy, user.UpdatedAt, user.Version)
	if err != nil {
		return fmt.Errorf("update user: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrStaleUserVersion
	}
	return nil
}

const userSelect = `
	SELECT u.id, u.farm_id, u.username, u.email, u.password_hash, u.display_name, u.phone, u.status, u.must_change_password,
	       COALESCE(r.name, ''), u.created_by, u.created_at, u.updated_by, u.updated_at, u.version
	FROM users u
	LEFT JOIN user_roles ur ON ur.user_id = u.id
	LEFT JOIN roles r ON r.id = ur.role_id
`

func (r *PostgresRepository) scanOne(ctx context.Context, query string, args ...any) (User, error) {
	user, err := scanUser(database.Conn(ctx, r.pool).QueryRow(ctx, query, args...))
	if errors.Is(err, pgx.ErrNoRows) {
		return User{}, ErrUserNotFound
	}
	if err != nil {
		return User{}, fmt.Errorf("get user: %w", err)
	}
	return user, nil
}

type scanner interface {
	Scan(dest ...any) error
}

func scanUser(row scanner) (User, error) {
	var user User
	err := row.Scan(
		&user.ID, &user.FarmID, &user.Username, &user.Email, &user.PasswordHash, &user.DisplayName, &user.Phone, &user.Status,
		&user.MustChangePassword, &user.Role, &user.CreatedBy, &user.CreatedAt, &user.UpdatedBy, &user.UpdatedAt, &user.Version,
	)
	return user, err
}
