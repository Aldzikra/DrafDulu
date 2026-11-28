package auth

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5/pgconn"
	"golang.org/x/crypto/bcrypt"
)

var (
	ErrPasswordTooShort   = errors.New("Password must be at least 8 characters long")
	ErrEmailTaken         = errors.New("Email already registered")
	ErrFullNameTaken      = errors.New("Fullname already taken")
	ErrInvalidCredentials = errors.New("Invalid email or password")
	ErrInactive           = errors.New("Account is inactive")
)

type Service struct {
	repo      *Repository
	jwtSecret string
}

func NewService(repo *Repository, jwtSecret string) *Service {
	return &Service{repo: repo, jwtSecret: jwtSecret}
}

func (s *Service) Register(ctx context.Context, req RegisterRequest) (*User, error) {
	if len(req.Password) < 8 {
		return nil, ErrPasswordTooShort
	}

	hashed, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	user := &User{FullName: req.FullName, Email: req.Email, Jenjang: req.Jenjang, Sekolah: req.Sekolah, Password: string(hashed)}

	if err := s.repo.CreateUser(ctx, user); err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			if pgErr.ConstraintName == "users_full_name_key" {
				return nil, ErrFullNameTaken
			}
			return nil, ErrEmailTaken
		}
		return nil, err
	}

	return user, nil
}
