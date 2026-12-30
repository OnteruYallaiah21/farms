package roles

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"sri-renuka-dairy-api/internal/platform/database"
	apperrors "sri-renuka-dairy-api/internal/shared/errors"
)

type PostgresRepository struct {
	pool *pgxpool.Pool
}

func NewPostgresRepository(pool *pgxpool.Pool) *PostgresRepository {
	return &PostgresRepository{pool: pool}
}

func (r *PostgresRepository) ListRoles(ctx context.Context) ([]Role, error) {
	rows, err := database.Conn(ctx, r.pool).Query(ctx, `
		SELECT id, name, description FROM roles ORDER BY name
	`)
	if err != nil {
		return nil, fmt.Errorf("list roles: %w", err)
	}
	defer rows.Close()
	roles := make([]Role, 0)
	for rows.Next() {
		var role Role
		if err := rows.Scan(&role.ID, &role.Name, &role.Description); err != nil {
			return nil, fmt.Errorf("scan role: %w", err)
		}
		roles = append(roles, role)
	}
	return roles, rows.Err()
}

func (r *PostgresRepository) ListPermissions(ctx context.Context) ([]Permission, error) {
	rows, err := database.Conn(ctx, r.pool).Query(ctx, `
		SELECT id, code, description FROM permissions ORDER BY code
	`)
	if err != nil {
		return nil, fmt.Errorf("list permissions: %w", err)
	}
	defer rows.Close()
	permissions := make([]Permission, 0)
	for rows.Next() {
		var permission Permission
		if err := rows.Scan(&permission.ID, &permission.Code, &permission.Description); err != nil {
			return nil, fmt.Errorf("scan permission: %w", err)
		}
		permissions = append(permissions, permission)
	}
	return permissions, rows.Err()
}

func (r *PostgresRepository) PermissionsForRole(ctx context.Context, roleName string) ([]string, error) {
	rows, err := database.Conn(ctx, r.pool).Query(ctx, `
		SELECT p.code
		FROM permissions p
		INNER JOIN role_permissions rp ON rp.permission_id = p.id
		INNER JOIN roles r ON r.id = rp.role_id
		WHERE r.name = $1
		ORDER BY p.code
	`, roleName)
	if err != nil {
		return nil, fmt.Errorf("list role permissions: %w", err)
	}
	defer rows.Close()
	codes := make([]string, 0)
	for rows.Next() {
		var code string
		if err := rows.Scan(&code); err != nil {
			return nil, fmt.Errorf("scan permission code: %w", err)
		}
		codes = append(codes, code)
	}
	return codes, rows.Err()
}

func (r *PostgresRepository) RoleByName(ctx context.Context, name string) (Role, error) {
	var role Role
	err := database.Conn(ctx, r.pool).QueryRow(ctx, `
		SELECT id, name, description FROM roles WHERE name = $1
	`, name).Scan(&role.ID, &role.Name, &role.Description)
	if errors.Is(err, pgx.ErrNoRows) {
		return Role{}, apperrors.ErrNotFound
	}
	if err != nil {
		return Role{}, fmt.Errorf("get role: %w", err)
	}
	return role, nil
}

func (r *PostgresRepository) RoleByUserID(ctx context.Context, userID uuid.UUID) (Role, error) {
	var role Role
	err := database.Conn(ctx, r.pool).QueryRow(ctx, `
		SELECT r.id, r.name, r.description
		FROM roles r
		INNER JOIN user_roles ur ON ur.role_id = r.id
		WHERE ur.user_id = $1
	`, userID).Scan(&role.ID, &role.Name, &role.Description)
	if errors.Is(err, pgx.ErrNoRows) {
		return Role{}, apperrors.ErrNotFound
	}
	if err != nil {
		return Role{}, fmt.Errorf("get user role: %w", err)
	}
	return role, nil
}
