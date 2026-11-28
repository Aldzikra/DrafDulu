package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
)

func newRateLimitTestRouter(now func() time.Time) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(newRateLimit(30, time.Hour, now))
	r.GET("/api/draft", func(c *gin.Context) {
		c.Status(http.StatusOK)
	})
	return r
}

func hit(r *gin.Engine, ip string) int {
	req := httptest.NewRequest(http.MethodGet, "/api/draft", nil)
	req.RemoteAddr = ip + ":12345"
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w.Code
}

func TestRateLimit(t *testing.T) {
	t.Run("30 request pertama lolos, request ke-31 ditolak", func(t *testing.T) {
		r := newRateLimitTestRouter(time.Now)

		for i := 1; i <= 30; i++ {
			if got := hit(r, "10.0.0.1"); got != http.StatusOK {
				t.Fatalf("request ke-%d status = %d, want %d", i, got, http.StatusOK)
			}
		}
		if got := hit(r, "10.0.0.1"); got != http.StatusTooManyRequests {
			t.Errorf("request ke-31 status = %d, want %d", got, http.StatusTooManyRequests)
		}
	})

	t.Run("token terisi lagi setelah satu slot waktu", func(t *testing.T) {
		now := time.Date(2026, 11, 28, 10, 0, 0, 0, time.UTC)
		clock := func() time.Time { return now }
		r := newRateLimitTestRouter(clock)

		for i := 0; i < 30; i++ {
			hit(r, "10.0.0.2")
		}
		if got := hit(r, "10.0.0.2"); got != http.StatusTooManyRequests {
			t.Fatalf("status sebelum refill = %d, want %d", got, http.StatusTooManyRequests)
		}

		now = now.Add(2 * time.Minute)
		if got := hit(r, "10.0.0.2"); got != http.StatusOK {
			t.Errorf("status setelah refill = %d, want %d", got, http.StatusOK)
		}
		if got := hit(r, "10.0.0.2"); got != http.StatusTooManyRequests {
			t.Errorf("status setelah token habis = %d, want %d", got, http.StatusTooManyRequests)
		}
	})

	t.Run("IP berbeda punya kuota sendiri", func(t *testing.T) {
		r := newRateLimitTestRouter(time.Now)

		for i := 0; i < 30; i++ {
			hit(r, "10.0.0.3")
		}
		if got := hit(r, "10.0.0.3"); got != http.StatusTooManyRequests {
			t.Fatalf("IP pertama status = %d, want %d", got, http.StatusTooManyRequests)
		}
		if got := hit(r, "10.0.0.4"); got != http.StatusOK {
			t.Errorf("IP kedua status = %d, want %d", got, http.StatusOK)
		}
	})
}
