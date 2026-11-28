package middleware_test

import (
	"bytes"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"drafdulu/backend/pkg/middleware"
)

func TestLoggingTidakMencatatIsiTeks(t *testing.T) {
	gin.SetMode(gin.TestMode)

	var buf bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&buf, nil))

	r := gin.New()
	r.Use(middleware.Logging(logger))
	r.POST("/api/draft", func(c *gin.Context) {
		c.Status(http.StatusOK)
	})

	req := httptest.NewRequest(http.MethodPost, "/api/draft", strings.NewReader(`{"input":"isi pesan rahasia"}`))
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	logged := buf.String()
	if !strings.Contains(logged, `"path":"/api/draft"`) {
		t.Errorf("log tidak memuat path: %s", logged)
	}
	if !strings.Contains(logged, `"status":200`) {
		t.Errorf("log tidak memuat status: %s", logged)
	}
	if strings.Contains(logged, "rahasia") {
		t.Errorf("log membocorkan isi teks pengguna: %s", logged)
	}
}
