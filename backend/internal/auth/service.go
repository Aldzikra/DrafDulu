package auth

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"golang.org/x/crypto/bcrypt"
)

var (
	ErrPasswordTooShort   = errors.New("Password must be at least 8 characters long")
	ErrEmailTaken         = errors.New("Email already registered")
	ErrFullNameTaken      = errors.New("Fullname already taken")
	ErrInvalidCredentials = errors.New("Invalid email or password")
	ErrInvalidJenjang     = errors.New("Invalid jenjang")
)

type Service struct {
	repo      Repository
	jwtSecret string
}

func NewService(repo Repository, jwtSecret string) *Service {
	return &Service{repo: repo, jwtSecret: jwtSecret}
}

func (s *Service) Register(ctx context.Context, req RegisterRequest) (*User, error) {
	if len(req.Password) < 8 {
		return nil, ErrPasswordTooShort
	}
	if !Jenjangs[req.Jenjang] {
		return nil, ErrInvalidJenjang
	}

	hashed, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, fmt.Errorf("auth: hash password: %w", err)
	}

	user := &User{
		FullName: strings.TrimSpace(req.FullName),
		Email:    strings.ToLower(strings.TrimSpace(req.Email)), // UNIQUE di DB case-sensitive → simpan lowercase
		Jenjang:  req.Jenjang,
		Sekolah:  strings.TrimSpace(req.Sekolah),
		Password: string(hashed),
	}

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

func (s *Service) Login(ctx context.Context, req LoginRequest) (string, *User, error) {
	user, err := s.repo.GetUserByEmail(ctx, req.Email)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", nil, ErrInvalidCredentials
	}
	if err != nil {
		return "", nil, err
	}

	if bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password)) != nil {
		return "", nil, ErrInvalidCredentials
	}

	now := time.Now()
	token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"user_id": user.Id,
		"exp":     now.Add(24 * time.Hour).Unix(),
		"iat":     now.Unix(),
	}).SignedString([]byte(s.jwtSecret))
	if err != nil {
		return "", nil, err
	}

	return token, user, nil
}
