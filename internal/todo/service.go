package todo

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
)

type Service struct {
	db *sql.DB
}

func NewService(db *sql.DB) *Service {
	return &Service{db: db}
}

func (s *Service) Create(ctx context.Context, userID uuid.UUID, req CreateRequest) (*Response, error) {
	title := strings.TrimSpace(req.Title)
	if title == "" {
		return nil, fmt.Errorf("title is required")
	}
	var id uuid.UUID
	var uid uuid.UUID
	var completed bool
	var createdAt, updatedAt time.Time
	err := s.db.QueryRowContext(ctx, `
		INSERT INTO todos (user_id, title) VALUES ($1, $2)
		RETURNING id, user_id, title, completed, created_at, updated_at`,
		userID, title,
	).Scan(&id, &uid, &title, &completed, &createdAt, &updatedAt)
	if err != nil {
		return nil, err
	}
	return &Response{
		ID: id.String(), UserID: uid.String(), Title: title, Completed: completed,
		CreatedAt: createdAt, UpdatedAt: updatedAt,
	}, nil
}

func (s *Service) List(ctx context.Context, userID uuid.UUID) ([]Response, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT id, user_id, title, completed, created_at, updated_at
		FROM todos
		WHERE user_id = $1
		ORDER BY created_at DESC`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]Response, 0)
	for rows.Next() {
		var r Response
		var id, uid uuid.UUID
		if err := rows.Scan(&id, &uid, &r.Title, &r.Completed, &r.CreatedAt, &r.UpdatedAt); err != nil {
			return nil, err
		}
		r.ID, r.UserID = id.String(), uid.String()
		out = append(out, r)
	}
	return out, rows.Err()
}

func (s *Service) GetByID(ctx context.Context, userID uuid.UUID, idStr string) (*Response, error) {
	id, err := uuid.Parse(idStr)
	if err != nil {
		return nil, fmt.Errorf("invalid id")
	}
	var r Response
	var rid, uid uuid.UUID
	err = s.db.QueryRowContext(ctx, `
		SELECT id, user_id, title, completed, created_at, updated_at
		FROM todos WHERE id = $1`, id,
	).Scan(&rid, &uid, &r.Title, &r.Completed, &r.CreatedAt, &r.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("not found")
	}
	if err != nil {
		return nil, err
	}
	if uid != userID {
		return nil, fmt.Errorf("forbidden")
	}
	r.ID, r.UserID = rid.String(), uid.String()
	return &r, nil
}

func (s *Service) Update(ctx context.Context, userID uuid.UUID, idStr string, req UpdateRequest) (*Response, error) {
	cur, err := s.GetByID(ctx, userID, idStr)
	if err != nil {
		return nil, err
	}
	id, _ := uuid.Parse(idStr)
	title := cur.Title
	if req.Title != nil {
		t := strings.TrimSpace(*req.Title)
		if t == "" {
			return nil, fmt.Errorf("title cannot be empty")
		}
		title = t
	}
	completed := cur.Completed
	if req.Completed != nil {
		completed = *req.Completed
	}

	var updatedAt time.Time
	var rid, uid uuid.UUID
	err = s.db.QueryRowContext(ctx, `
		UPDATE todos SET title = $1, completed = $2, updated_at = CURRENT_TIMESTAMP
		WHERE id = $3 AND user_id = $4
		RETURNING id, user_id, title, completed, created_at, updated_at`,
		title, completed, id, userID,
	).Scan(&rid, &uid, &title, &completed, &cur.CreatedAt, &updatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("not found")
	}
	if err != nil {
		return nil, err
	}
	return &Response{
		ID: rid.String(), UserID: uid.String(), Title: title, Completed: completed,
		CreatedAt: cur.CreatedAt, UpdatedAt: updatedAt,
	}, nil
}

func (s *Service) Delete(ctx context.Context, userID uuid.UUID, idStr string) error {
	id, err := uuid.Parse(idStr)
	if err != nil {
		return fmt.Errorf("invalid id")
	}
	res, err := s.db.ExecContext(ctx, `DELETE FROM todos WHERE id = $1 AND user_id = $2`, id, userID)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return fmt.Errorf("not found")
	}
	return nil
}
