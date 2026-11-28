package middleware_test

import (
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"

	"drafdulu/backend/pkg/middleware"
)

func TestBodyLimit(t *testing.T) {
	gin.SetMode(gin.TestMode)

	tests := []struct {
		name       string
		size       int
		wantStatus int
	}{
		{"body di bawah batas", 1024, http.StatusOK},
		{"body tepat di batas", int(middleware.DefaultMaxBodyBytes), http.StatusOK},
		{"body melebihi batas", int(middleware.DefaultMaxBodyBytes) + 1, http.StatusRequestEntityTooLarge},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := gin.New()
			r.Use(middleware.BodyLimit(middleware.DefaultMaxBodyBytes))
			r.POST("/api/draft", func(c *gin.Context) {
				c.Status(http.StatusOK)
			})

			req := httptest.NewRequest(http.MethodPost, "/api/draft", bytes.NewReader(make([]byte, tt.size)))
			w := httptest.NewRecorder()
			r.ServeHTTP(w, req)

			if w.Code != tt.wantStatus {
				t.Errorf("status = %d, want %d", w.Code, tt.wantStatus)
			}
		})
	}
}

func TestBodyLimitTanpaContentLength(t *testing.T) {
	gin.SetMode(gin.TestMode)

	r := gin.New()
	r.Use(middleware.BodyLimit(middleware.DefaultMaxBodyBytes))
	r.POST("/api/draft", func(c *gin.Context) {
		if _, err := io.ReadAll(c.Request.Body); err != nil {
			c.Status(http.StatusRequestEntityTooLarge)
			return
		}
		c.Status(http.StatusOK)
	})

	req := httptest.NewRequest(http.MethodPost, "/api/draft", bytes.NewReader(make([]byte, int(middleware.DefaultMaxBodyBytes)+1)))
	req.ContentLength = -1
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusRequestEntityTooLarge {
		t.Errorf("status = %d, want %d", w.Code, http.StatusRequestEntityTooLarge)
	}
}
