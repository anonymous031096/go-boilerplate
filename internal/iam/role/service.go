package role

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"
)

type Service struct {
	db *sql.DB
}

func NewService(db *sql.DB) *Service {
	return &Service{db: db}
}

func (s *Service) Create(ctx context.Context, req Request) (*Response, error) {
	req.Code = strings.TrimSpace(req.Code)
	req.Name = strings.TrimSpace(req.Name)
	if req.Code == "" || req.Name == "" {
		return nil, fmt.Errorf("code and name are required")
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	var id uuid.UUID
	err = tx.QueryRowContext(ctx, `
		INSERT INTO roles (code, name) VALUES ($1, $2)
		RETURNING id`,
		req.Code, req.Name,
	).Scan(&id)
	if err != nil {
		if strings.Contains(err.Error(), "unique") || strings.Contains(err.Error(), "duplicate") {
			return nil, fmt.Errorf("role code already exists")
		}
		return nil, err
	}

	if err := s.replaceRolePermissions(ctx, tx, id, req.PermissionCodes); err != nil {
		return nil, err
	}

	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return s.GetByID(ctx, id.String())
}

func (s *Service) Update(ctx context.Context, idStr string, req Request) (*Response, error) {
	id, err := uuid.Parse(idStr)
	if err != nil {
		return nil, fmt.Errorf("invalid id")
	}

	var existing string
	err = s.db.QueryRowContext(ctx, `SELECT code FROM roles WHERE id = $1`, id).Scan(&existing)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("not found")
	}
	if err != nil {
		return nil, err
	}
	if existing == "USER" || existing == "ADMIN" {
		return nil, fmt.Errorf("cannot modify system role")
	}

	req.Name = strings.TrimSpace(req.Name)
	if req.Name == "" {
		return nil, fmt.Errorf("name is required")
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	_, err = tx.ExecContext(ctx, `UPDATE roles SET name = $1, updated_at = CURRENT_TIMESTAMP WHERE id = $2`, req.Name, id)
	if err != nil {
		return nil, err
	}

	if err := s.replaceRolePermissions(ctx, tx, id, req.PermissionCodes); err != nil {
		return nil, err
	}

	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return s.GetByID(ctx, idStr)
}

func (s *Service) replaceRolePermissions(ctx context.Context, tx *sql.Tx, roleID uuid.UUID, codes []string) error {
	_, err := tx.ExecContext(ctx, `DELETE FROM role_permissions WHERE role_id = $1`, roleID)
	if err != nil {
		return err
	}
	for _, c := range codes {
		c = strings.TrimSpace(c)
		if c == "" {
			continue
		}
		var pid uuid.UUID
		err := tx.QueryRowContext(ctx, `SELECT id FROM permissions WHERE code = $1`, c).Scan(&pid)
		if errors.Is(err, sql.ErrNoRows) {
			return fmt.Errorf("unknown permission: %s", c)
		}
		if err != nil {
			return err
		}
		_, err = tx.ExecContext(ctx, `
			INSERT INTO role_permissions (role_id, permission_id) VALUES ($1, $2)
			ON CONFLICT DO NOTHING`,
			roleID, pid,
		)
		if err != nil {
			return err
		}
	}
	return nil
}

func (s *Service) List(ctx context.Context) ([]Response, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT id, code, name FROM roles ORDER BY code`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]Response, 0)
	for rows.Next() {
		var id uuid.UUID
		var r Response
		if err := rows.Scan(&id, &r.Code, &r.Name); err != nil {
			return nil, err
		}
		r.ID = id.String()
		codes, err := s.permissionCodesForRole(ctx, s.db, id)
		if err != nil {
			return nil, err
		}
		r.PermissionCodes = codes
		out = append(out, r)
	}
	return out, rows.Err()
}

func (s *Service) GetByID(ctx context.Context, idStr string) (*Response, error) {
	id, err := uuid.Parse(idStr)
	if err != nil {
		return nil, fmt.Errorf("invalid id")
	}
	var r Response
	var uid uuid.UUID
	err = s.db.QueryRowContext(ctx, `
		SELECT id, code, name FROM roles WHERE id = $1`, id,
	).Scan(&uid, &r.Code, &r.Name)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("not found")
	}
	if err != nil {
		return nil, err
	}
	r.ID = uid.String()
	r.PermissionCodes, err = s.permissionCodesForRole(ctx, s.db, id)
	if err != nil {
		return nil, err
	}
	return &r, nil
}

func (s *Service) permissionCodesForRole(ctx context.Context, db queryRower, roleID uuid.UUID) ([]string, error) {
	rows, err := db.QueryContext(ctx, `
		SELECT p.code
		FROM role_permissions rp
		JOIN permissions p ON p.id = rp.permission_id
		WHERE rp.role_id = $1
		ORDER BY p.code`, roleID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]string, 0)
	for rows.Next() {
		var c string
		if err := rows.Scan(&c); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

type queryRower interface {
	QueryContext(context.Context, string, ...any) (*sql.Rows, error)
}

func (s *Service) Delete(ctx context.Context, idStr string) error {
	id, err := uuid.Parse(idStr)
	if err != nil {
		return fmt.Errorf("invalid id")
	}
	var code string
	err = s.db.QueryRowContext(ctx, `SELECT code FROM roles WHERE id = $1`, id).Scan(&code)
	if errors.Is(err, sql.ErrNoRows) {
		return fmt.Errorf("not found")
	}
	if err != nil {
		return err
	}
	if code == "USER" || code == "ADMIN" {
		return fmt.Errorf("cannot delete system role")
	}
	_, err = s.db.ExecContext(ctx, `DELETE FROM roles WHERE id = $1`, id)
	return err
}
