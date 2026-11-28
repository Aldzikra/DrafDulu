package middleware_test

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"

	"drafdulu/backend/pkg/middleware"
)

func TestLimiter(t *testing.T) {
	now := time.Date(2026, 11, 28, 10, 0, 0, 0, time.UTC)

	t.Run("30 request pertama lolos, request ke-31 ditolak", func(t *testing.T) {
		limiter := middleware.NewLimiter(30, time.Hour)

		for i := 1; i <= 30; i++ {
			if !limiter.AllowAt("10.0.0.1", now) {
				t.Fatalf("request ke-%d ditolak, want lolos", i)
			}
		}
		if limiter.AllowAt("10.0.0.1", now) {
			t.Error("request ke-31 lolos, want ditolak")
		}
	})

	t.Run("token terisi lagi setelah satu slot waktu", func(t *testing.T) {
		limiter := middleware.NewLimiter(30, time.Hour)

		for i := 0; i < 30; i++ {
			limiter.AllowAt("10.0.0.2", now)
		}
		if limiter.AllowAt("10.0.0.2", now) {
			t.Fatal("request sebelum refill lolos, want ditolak")
		}

		refillAt := now.Add(2 * time.Minute)
		if !limiter.AllowAt("10.0.0.2", refillAt) {
			t.Error("request setelah refill ditolak, want lolos")
		}
		if limiter.AllowAt("10.0.0.2", refillAt) {
			t.Error("request setelah token habis lolos, want ditolak")
		}
	})

	t.Run("IP berbeda punya kuota sendiri", func(t *testing.T) {
		limiter := middleware.NewLimiter(30, time.Hour)

		for i := 0; i < 30; i++ {
			limiter.AllowAt("10.0.0.3", now)
		}
		if limiter.AllowAt("10.0.0.3", now) {
			t.Fatal("IP pertama masih lolos, want ditolak")
		}
		if !limiter.AllowAt("10.0.0.4", now) {
			t.Error("IP kedua ditolak, want lolos")
		}
	})
}

func TestRateLimitMiddleware(t *testing.T) {
	gin.SetMode(gin.TestMode)

	r := gin.New()
	r.Use(middleware.NewRateLimit(1, time.Hour))
	r.GET("/api/draft", func(c *gin.Context) {
		c.Status(http.StatusOK)
	})

	hit := func() int {
		req := httptest.NewRequest(http.MethodGet, "/api/draft", nil)
		req.RemoteAddr = "10.0.0.5:12345"
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		return w.Code
	}

	if got := hit(); got != http.StatusOK {
		t.Fatalf("request pertama status = %d, want %d", got, http.StatusOK)
	}
	if got := hit(); got != http.StatusTooManyRequests {
		t.Errorf("request kedua status = %d, want %d", got, http.StatusTooManyRequests)
	}
}
