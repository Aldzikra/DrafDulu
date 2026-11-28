package auth_test

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/golang-jwt/jwt/v5"

	"drafdulu/backend/internal/auth"
)

const secret = "test-secret-yang-panjangnya-minimal-32-karakter"

func validReq() auth.RegisterRequest {
	return auth.RegisterRequest{FullName: "Rani", Email: "Rani@Kampus.ac.id", Jenjang: "Mahasiswa S1", Password: "rahasia123"}
}

func TestRegister(t *testing.T) {
	tests := []struct {
		name string
		mod  func(*auth.RegisterRequest)
		want error
	}{
		{"valid", func(*auth.RegisterRequest) {}, nil},
		{"password pendek", func(r *auth.RegisterRequest) { r.Password = "pendek" }, auth.ErrPasswordTooShort},
		{"jenjang tidak valid", func(r *auth.RegisterRequest) { r.Jenjang = "SD" }, auth.ErrInvalidJenjang},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := auth.NewService(NewMockRepository(), secret)
			req := validReq()
			tt.mod(&req)
			_, err := svc.Register(context.Background(), req)
			if !errors.Is(err, tt.want) {
				t.Fatalf("err = %v, want %v", err, tt.want)
			}
		})
	}
}

func TestRegisterEmailDuplikatBedaHuruf(t *testing.T) {
	svc := auth.NewService(NewMockRepository(), secret)
	if _, err := svc.Register(context.Background(), validReq()); err != nil {
		t.Fatal(err)
	}
	req := validReq()
	req.Email = "rani@KAMPUS.ac.id"
	if _, err := svc.Register(context.Background(), req); !errors.Is(err, auth.ErrEmailTaken) {
		t.Fatalf("err = %v, want ErrEmailTaken", err)
	}
}

func TestRegisterTidakMengirimHashPassword(t *testing.T) {
	svc := auth.NewService(NewMockRepository(), secret)
	u, err := svc.Register(context.Background(), validReq())
	if err != nil {
		t.Fatal(err)
	}
	b, _ := json.Marshal(u)
	if strings.Contains(string(b), "password") || strings.Contains(string(b), "$2a$") {
		t.Fatalf("hash bocor di JSON: %s", b)
	}
}

func TestLogin(t *testing.T) {
	svc := auth.NewService(NewMockRepository(), secret)
	if _, err := svc.Register(context.Background(), validReq()); err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name, email, password string
		want                  error
	}{
		{"benar", "rani@kampus.ac.id", "rahasia123", nil},
		{"password salah", "rani@kampus.ac.id", "salahsekali1", auth.ErrInvalidCredentials},
		{"email tidak ada", "budi@kampus.ac.id", "rahasia123", auth.ErrInvalidCredentials},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			token, user, err := svc.Login(context.Background(), auth.LoginRequest{Email: tt.email, Password: tt.password})
			if !errors.Is(err, tt.want) {
				t.Fatalf("err = %v, want %v", err, tt.want)
			}
			if tt.want != nil {
				if token != "" || user != nil {
					t.Fatalf("gagal login tapi dapat token/user")
				}
				return
			}
			claims := jwt.MapClaims{}
			if _, err := jwt.ParseWithClaims(token, claims, func(*jwt.Token) (any, error) { return []byte(secret), nil }); err != nil {
				t.Fatalf("token tidak valid: %v", err)
			}
			if claims["user_id"] != user.Id {
				t.Fatalf("user_id = %v, want %v", claims["user_id"], user.Id)
			}
		})
	}
}
