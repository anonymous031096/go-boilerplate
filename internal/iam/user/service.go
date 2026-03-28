package user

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

// List returns users (bounded).
func (s *Service) List(ctx context.Context, limit int) ([]Response, error) {
	if limit <= 0 || limit > 500 {
		limit = 100
	}
	rows, err := s.db.QueryContext(ctx, `
		SELECT id, username, email, created_at, updated_at
		FROM users
		ORDER BY created_at DESC
		LIMIT $1`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]Response, 0)
	for rows.Next() {
		var u Response
		var id uuid.UUID
		if err := rows.Scan(&id, &u.Username, &u.Email, &u.CreatedAt, &u.UpdatedAt); err != nil {
			return nil, err
		}
		u.ID = id.String()
		out = append(out, u)
	}
	return out, rows.Err()
}

// GetByID returns a user by id.
func (s *Service) GetByID(ctx context.Context, id string) (*Response, error) {
	uid, err := uuid.Parse(id)
	if err != nil {
		return nil, fmt.Errorf("invalid id")
	}
	var u Response
	var uid2 uuid.UUID
	err = s.db.QueryRowContext(ctx, `
		SELECT id, username, email, created_at, updated_at
		FROM users WHERE id = $1`, uid,
	).Scan(&uid2, &u.Username, &u.Email, &u.CreatedAt, &u.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("not found")
	}
	if err != nil {
		return nil, err
	}
	u.ID = uid2.String()
	return &u, nil
}

// SetDirectPermissions replaces rows in user_permissions for the given user.
func (s *Service) SetDirectPermissions(ctx context.Context, targetID string, codes []string) error {
	uid, err := uuid.Parse(targetID)
	if err != nil {
		return fmt.Errorf("invalid id")
	}

	var exists bool
	err = s.db.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM users WHERE id = $1)`, uid).Scan(&exists)
	if err != nil {
		return err
	}
	if !exists {
		return fmt.Errorf("not found")
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	_, err = tx.ExecContext(ctx, `DELETE FROM user_permissions WHERE user_id = $1`, uid)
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
			INSERT INTO user_permissions (user_id, permission_id) VALUES ($1, $2)
			ON CONFLICT DO NOTHING`,
			uid, pid,
		)
		if err != nil {
			return err
		}
	}

	return tx.Commit()
}
