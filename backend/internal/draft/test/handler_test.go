package draft_test

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"

	"drafdulu/backend/internal/draft"
)

func newTestHandler(llmOutput string, err error) *draft.Handler {
	llm := &fakeLLM{output: llmOutput, err: err}
	repo := &MockRepository{}
	svc := draft.NewService(repo, llm, "model-uji", func() time.Time { return jam(10) }, func() string { return "id-uji" })
	return draft.NewHandler(svc)
}

// callHandlerCreate memanggil metode Create handler langsung via router Gin.
func callHandlerCreate(handler *draft.Handler, body string) *httptest.ResponseRecorder {
	// Buat router dan register route
	r := gin.New()
	draft.RegisterRoutes(r, handler)
	// Kirim request langsung ke router
	req := httptest.NewRequest(http.MethodPost, "/api/draft", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

func TestHandlerCreate(t *testing.T) {
	tests := []struct {
		name       string
		llmOutput  string
		llmErr     error
		expectedOK bool
		checkResp  func(t *testing.T, resp *draft.CreateDraftResponse)
	}{
		{
			name:       "sukses JSON",
			llmOutput:  `{"draft":"Halo Pak","changes":[]}`,
			llmErr:     nil,
			expectedOK: true,
			checkResp: func(t *testing.T, resp *draft.CreateDraftResponse) {
				t.Helper()
				if resp.Draft != "Halo Pak" {
					t.Errorf("draft = %q", resp.Draft)
				}
				if len(resp.Changes) != 0 {
					t.Errorf("changes = %v, want empty", resp.Changes)
				}
			},
		},
		{
			name:       "sukses teks mentah",
			llmOutput:  "Halo, Bapak.",
			llmErr:     nil,
			expectedOK: true,
			checkResp: func(t *testing.T, resp *draft.CreateDraftResponse) {
				t.Helper()
				if resp.Draft != "Halo, Bapak." {
					t.Errorf("draft = %q", resp.Draft)
				}
			},
		},
		{
			name:       "LLM error upstream",
			llmOutput:  "",
			llmErr:     errors.New("koneksi putus"),
			expectedOK: false,
		},
		{
			name:       "mode baca balasan error",
			llmOutput:  `{"draft":"Halo"}`,
			llmErr:     nil,
			expectedOK: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			handler := newTestHandler(tt.llmOutput, tt.llmErr)
			w := callHandlerCreate(handler, `{"mode":"dosen","input":"halo pak"}`)
			if tt.expectedOK {
				if w.Code != http.StatusOK {
					t.Fatalf("status = %d, want %d", w.Code, http.StatusOK)
				}
				var resp draft.CreateDraftResponse
				if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
					t.Fatalf("unmarshal: %v", err)
				}
				tt.checkResp(t, &resp)
			} else {
				if w.Code == http.StatusOK {
					t.Error("status = 200, want error status")
				}
			}
		})
	}
}

func TestHandlerValidationError(t *testing.T) {
	handler := newTestHandler("", errors.New("mode wajib diisi"))

	w := callHandlerCreate(handler, `{"mode":""}`)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", w.Code, http.StatusBadRequest)
	}

	var body struct {
		Error draft.ValidationError `json:"error"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if body.Error.Field != "mode" {
		t.Errorf("field = %q, want %q", body.Error.Field, "mode")
	}
}

func TestHandlerRegisterRoutes(t *testing.T) {
	r := gin.New()
	h := newTestHandler(`{"draft":"Bisaaja","changes":[]}`, nil)
	draft.RegisterRoutes(r, h)

	// Test dengan memasukkan request ke router yang sudah terdaftar
	req := httptest.NewRequest(http.MethodPost, "/api/draft", strings.NewReader(`{"mode":"dosen","input":"halo"}`))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", w.Code, http.StatusOK)
	}
	var resp draft.CreateDraftResponse
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if resp.Draft != "Bisaaja" {
		t.Errorf("draft = %q, want %q", resp.Draft, "Bisaaja")
	}
}

func TestHandlerCreateDenganProfile(t *testing.T) {
	handler := newTestHandler(`{"draft":"Halo [nama], NIM [NIM].","changes":["Menambahkan identitas"]}`, nil)

	w := callHandlerCreate(handler, `{"mode":"dosen","input":"halo","formality":"netral","profile":{"nama":"Rani","nim":"2201234","kelas":"TI-3A","dosen":"Dr. Budi"},"variant":"default","client_time":"2026-11-28T10:00:00+07:00"}`)

	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", w.Code, http.StatusOK)
	}

	var resp draft.CreateDraftResponse
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if resp.Draft != "Halo Rani, NIM 2201234." {
		t.Errorf("draft = %q, want %q", resp.Draft, "Halo Rani, NIM 2201234.")
	}
	if len(resp.Changes) != 1 || resp.Changes[0] != "Menambahkan identitas" {
		t.Errorf("changes = %v", resp.Changes)
	}
}
