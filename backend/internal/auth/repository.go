package auth

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository interface {
	CreateUser(ctx context.Context, user *User) error
	// GetUserByEmail mengembalikan pgx.ErrNoRows bila tidak ada.
	GetUserByEmail(ctx context.Context, email string) (*User, error)
}

type PostgresRepository struct {
	db *pgxpool.Pool
}

func NewRepository(db *pgxpool.Pool) *PostgresRepository {
	return &PostgresRepository{db: db}
}

func (r *PostgresRepository) CreateUser(ctx context.Context, user *User) error {
	const query = `
		INSERT INTO users (full_name, email, jenjang, sekolah, password)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, created_at, updated_at`

	err := r.db.QueryRow(ctx, query, user.FullName, user.Email, user.Jenjang, user.Sekolah, user.Password).
		Scan(&user.Id, &user.CreatedAt, &user.UpdatedAt)
	if err != nil {
		return fmt.Errorf("auth: create user: %w", err)
	}
	return nil
}

func (r *PostgresRepository) GetUserByEmail(ctx context.Context, email string) (*User, error) {
	const query = `
		SELECT id, full_name, email, password, jenjang, COALESCE(sekolah, ''), created_at, updated_at
		FROM users
		WHERE lower(email) = lower($1)`

	var u User
	err := r.db.QueryRow(ctx, query, email).
		Scan(&u.Id, &u.FullName, &u.Email, &u.Password, &u.Jenjang, &u.Sekolah, &u.CreatedAt, &u.UpdatedAt)
	if err != nil {
		return nil, fmt.Errorf("auth: get user by email: %w", err)
	}
	return &u, nil
}
