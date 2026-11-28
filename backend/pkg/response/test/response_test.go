package response_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"

	"drafdulu/backend/pkg/response"
)

func newRouter(handler gin.HandlerFunc) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.GET("/", handler)
	return r
}

func TestJSON(t *testing.T) {
	r := newRouter(func(c *gin.Context) {
		response.JSON(c, http.StatusCreated, gin.H{"draft_id": "abc"})
	})

	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/", nil))

	if w.Code != http.StatusCreated {
		t.Fatalf("status = %d, want %d", w.Code, http.StatusCreated)
	}
	if ct := w.Header().Get("Content-Type"); ct != "application/json; charset=utf-8" {
		t.Errorf("Content-Type = %q, want application/json", ct)
	}

	var body map[string]string
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode body: %v", err)
	}
	if body["draft_id"] != "abc" {
		t.Errorf("draft_id = %q, want abc", body["draft_id"])
	}
}

func TestOK(t *testing.T) {
	r := newRouter(func(c *gin.Context) {
		response.OK(c, gin.H{"ok": true})
	})

	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/", nil))

	if w.Code != http.StatusOK {
		t.Errorf("status = %d, want %d", w.Code, http.StatusOK)
	}
}

func TestError(t *testing.T) {
	r := newRouter(func(c *gin.Context) {
		response.Error(c, http.StatusBadRequest, response.CodeValidation, "Input tidak valid.")
	})

	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/", nil))

	if w.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", w.Code, http.StatusBadRequest)
	}

	var body struct {
		Error struct {
			Code    string `json:"code"`
			Message string `json:"message"`
		} `json:"error"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode body: %v", err)
	}
	if body.Error.Code != response.CodeValidation {
		t.Errorf("code = %q, want %q", body.Error.Code, response.CodeValidation)
	}
	if body.Error.Message != "Input tidak valid." {
		t.Errorf("message = %q, want %q", body.Error.Message, "Input tidak valid.")
	}
}
