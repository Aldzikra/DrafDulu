package auth_test

import (
	"context"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"drafdulu/backend/internal/auth"
)

// MockRepository menyimpan user di memori, meniru UNIQUE(email) Postgres.
type MockRepository struct {
	users map[string]*auth.User
}

func NewMockRepository() *MockRepository {
	return &MockRepository{users: map[string]*auth.User{}}
}

func (m *MockRepository) CreateUser(_ context.Context, u *auth.User) error {
	if _, ok := m.users[u.Email]; ok {
		return &pgconn.PgError{Code: "23505", ConstraintName: "users_email_key"}
	}
	u.Id = "u-1"
	cp := *u
	m.users[u.Email] = &cp
	return nil
}

func (m *MockRepository) GetUserByEmail(_ context.Context, email string) (*auth.User, error) {
	u, ok := m.users[strings.ToLower(email)]
	if !ok {
		return nil, pgx.ErrNoRows
	}
	cp := *u
	return &cp, nil
}
