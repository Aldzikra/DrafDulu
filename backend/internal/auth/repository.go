package auth

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository struct {
	db *pgxpool.Pool
}

func NewRepository(db *pgxpool.Pool) *Repository {
	return &Repository{db: db}
}

func (r *Repository) CreateUser(ctx context.Context, user *User) error {
	query := `
		INSERT INTO users (full_name, email, jenjang, sekolah, password)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, email, created_at, updated_at
	`

	return r.db.QueryRow(ctx, query, user.FullName, user.Email, user.Jenjang, user.Sekolah, user.Password).Scan(
		&user.Id,
		&user.FullName,
		&user.Email,
		&user.Jenjang,
		&user.Sekolah,
		&user.CreatedAt,
		&user.UpdatedAt,
	)
}

func (r *Repository) GetUserByEmail(ctx context.Context, email string) (*User, error) {
	query := `
		SELECT * 
		FROM users
		WHERE lower(email) = lower($1)
	`

	var user User
	err := r.db.QueryRow(ctx, query, email).Scan(
		&user.Id,
		&user.FullName,
		&user.Email,
		&user.Jenjang,
		&user.Sekolah,
		&user.Password,
		&user.CreatedAt,
		&user.UpdatedAt,
	)

	if err != nil {
		return nil, err
	}

	return &user, nil
}
