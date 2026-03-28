package auth

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"sort"
	"strings"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"

	"go-boilerplate/internal/config"
)

// Service handles authentication and token issuance.
type Service struct {
	db  *sql.DB
	cfg *config.Config
}

func NewService(db *sql.DB, cfg *config.Config) *Service {
	return &Service{db: db, cfg: cfg}
}

// Signup creates a user with role USER and returns tokens.
func (s *Service) Signup(ctx context.Context, req SignupRequest) (*TokenPair, error) {
	req.Username = strings.TrimSpace(req.Username)
	req.Email = strings.TrimSpace(strings.ToLower(req.Email))
	if req.Username == "" || req.Email == "" || req.Password == "" {
		return nil, fmt.Errorf("username, email, and password are required")
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	var userID uuid.UUID
	err = tx.QueryRowContext(ctx, `
		INSERT INTO users (username, email, password_hash)
		VALUES ($1, $2, $3)
		RETURNING id`,
		req.Username, req.Email, string(hash),
	).Scan(&userID)
	if err != nil {
		if strings.Contains(err.Error(), "unique") || strings.Contains(err.Error(), "duplicate") {
			return nil, fmt.Errorf("username or email already exists")
		}
		return nil, err
	}

	var roleID uuid.UUID
	err = tx.QueryRowContext(ctx, `SELECT id FROM roles WHERE code = 'USER'`).Scan(&roleID)
	if err != nil {
		return nil, fmt.Errorf("USER role not seeded: %w", err)
	}

	_, err = tx.ExecContext(ctx, `
		INSERT INTO user_roles (user_id, role_id) VALUES ($1, $2)`,
		userID, roleID,
	)
	if err != nil {
		return nil, err
	}

	if err := tx.Commit(); err != nil {
		return nil, err
	}

	return s.issueTokens(ctx, userID)
}

// Signin verifies credentials and returns tokens.
func (s *Service) Signin(ctx context.Context, req SigninRequest) (*TokenPair, error) {
	req.Email = strings.TrimSpace(strings.ToLower(req.Email))
	if req.Email == "" || req.Password == "" {
		return nil, fmt.Errorf("email and password are required")
	}

	var userID uuid.UUID
	var hash string
	err := s.db.QueryRowContext(ctx, `
		SELECT id, password_hash FROM users WHERE email = $1`, req.Email,
	).Scan(&userID, &hash)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("invalid credentials")
	}
	if err != nil {
		return nil, err
	}

	if err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(req.Password)); err != nil {
		return nil, fmt.Errorf("invalid credentials")
	}

	return s.issueTokens(ctx, userID)
}

// Refresh issues new tokens from a valid refresh JWT.
func (s *Service) Refresh(ctx context.Context, refreshToken string) (*TokenPair, error) {
	refreshToken = strings.TrimSpace(refreshToken)
	if refreshToken == "" {
		return nil, fmt.Errorf("refresh_token is required")
	}

	rc, err := ParseRefreshToken(refreshToken, s.cfg.RefreshSecret)
	if err != nil {
		return nil, fmt.Errorf("invalid refresh token")
	}

	userID, err := uuid.Parse(rc.Subject)
	if err != nil {
		return nil, fmt.Errorf("invalid refresh token")
	}

	var exists bool
	err = s.db.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM users WHERE id = $1)`, userID).Scan(&exists)
	if err != nil {
		return nil, err
	}
	if !exists {
		return nil, fmt.Errorf("user not found")
	}

	return s.issueTokens(ctx, userID)
}

func (s *Service) issueTokens(ctx context.Context, userID uuid.UUID) (*TokenPair, error) {
	var email string
	err := s.db.QueryRowContext(ctx, `SELECT email FROM users WHERE id = $1`, userID).Scan(&email)
	if err != nil {
		return nil, err
	}

	roles, direct, err := loadAccessSnapshot(ctx, s.db, userID)
	if err != nil {
		return nil, err
	}

	access, err := SignAccessToken(s.cfg.AccessSecret, userID, email, roles, direct, s.cfg.AccessTTL)
	if err != nil {
		return nil, err
	}
	refresh, err := SignRefreshToken(s.cfg.RefreshSecret, userID, s.cfg.RefreshTTL)
	if err != nil {
		return nil, err
	}

	return &TokenPair{
		AccessToken:  access,
		RefreshToken: refresh,
		TokenType:    "Bearer",
		ExpiresIn:    int64(s.cfg.AccessTTL.Seconds()),
	}, nil
}

func loadAccessSnapshot(ctx context.Context, db *sql.DB, userID uuid.UUID) ([]RoleClaim, []string, error) {
	rrows, err := db.QueryContext(ctx, `
		SELECT r.code
		FROM user_roles ur
		JOIN roles r ON r.id = ur.role_id
		WHERE ur.user_id = $1
		ORDER BY r.code`,
		userID,
	)
	if err != nil {
		return nil, nil, err
	}
	roleOrder := make([]string, 0)
	for rrows.Next() {
		var code string
		if err := rrows.Scan(&code); err != nil {
			_ = rrows.Close()
			return nil, nil, err
		}
		roleOrder = append(roleOrder, code)
	}
	if err := rrows.Err(); err != nil {
		_ = rrows.Close()
		return nil, nil, err
	}
	_ = rrows.Close()

	rows, err := db.QueryContext(ctx, `
		SELECT r.code, p.code
		FROM user_roles ur
		JOIN roles r ON r.id = ur.role_id
		JOIN role_permissions rp ON rp.role_id = r.id
		JOIN permissions p ON p.id = rp.permission_id
		WHERE ur.user_id = $1
		ORDER BY r.code, p.code`,
		userID,
	)
	if err != nil {
		return nil, nil, err
	}
	defer rows.Close()

	roleMap := make(map[string]map[string]struct{})
	for rows.Next() {
		var roleCode, permCode string
		if err := rows.Scan(&roleCode, &permCode); err != nil {
			return nil, nil, err
		}
		if _, ok := roleMap[roleCode]; !ok {
			roleMap[roleCode] = make(map[string]struct{})
		}
		roleMap[roleCode][permCode] = struct{}{}
	}
	if err := rows.Err(); err != nil {
		return nil, nil, err
	}

	roles := make([]RoleClaim, 0, len(roleOrder))
	for _, code := range roleOrder {
		perms := roleMap[code]
		if perms == nil {
			perms = make(map[string]struct{})
		}
		list := make([]string, 0, len(perms))
		for p := range perms {
			list = append(list, p)
		}
		sort.Strings(list)
		roles = append(roles, RoleClaim{Code: code, Permissions: list})
	}

	drows, err := db.QueryContext(ctx, `
		SELECT p.code
		FROM user_permissions up
		JOIN permissions p ON p.id = up.permission_id
		WHERE up.user_id = $1
		ORDER BY p.code`,
		userID,
	)
	if err != nil {
		return nil, nil, err
	}
	defer drows.Close()

	direct := make([]string, 0)
	for drows.Next() {
		var code string
		if err := drows.Scan(&code); err != nil {
			return nil, nil, err
		}
		direct = append(direct, code)
	}
	if err := drows.Err(); err != nil {
		return nil, nil, err
	}

	return roles, direct, nil
}
