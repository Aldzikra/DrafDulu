package llm_test

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"drafdulu/backend/pkg/llm"
)

func newTestClient(t *testing.T, serverURL string, cfg llm.Config) *llm.Client {
	t.Helper()

	cfg.APIKey = "kunci-uji"
	cfg.BaseURL = serverURL
	cfg.Model = "model-uji"
	if cfg.RetryDelay == 0 {
		cfg.RetryDelay = -1
	}

	client, err := llm.NewClient(cfg)
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	return client
}

func TestGenerate(t *testing.T) {
	var gotPath, gotAuth string
	var gotBody struct {
		Model    string `json:"model"`
		Messages []struct {
			Role    string `json:"role"`
			Content string `json:"content"`
		} `json:"messages"`
	}

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		gotAuth = r.Header.Get("Authorization")
		if err := json.NewDecoder(r.Body).Decode(&gotBody); err != nil {
			t.Errorf("decode request: %v", err)
		}
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, `{"choices":[{"message":{"role":"assistant","content":"  draf hasil  "}}]}`)
	}))
	defer srv.Close()

	client := newTestClient(t, srv.URL, llm.Config{})

	got, err := client.Generate(context.Background(), "tolong rapikan pesan ini")
	if err != nil {
		t.Fatalf("Generate: %v", err)
	}
	if got != "draf hasil" {
		t.Errorf("hasil = %q, want %q", got, "draf hasil")
	}
	if gotPath != "/chat/completions" {
		t.Errorf("path = %q, want /chat/completions", gotPath)
	}
	if gotAuth != "Bearer kunci-uji" {
		t.Errorf("Authorization = %q, want Bearer kunci-uji", gotAuth)
	}
	if gotBody.Model != "model-uji" {
		t.Errorf("model = %q, want model-uji", gotBody.Model)
	}
	if len(gotBody.Messages) != 1 || gotBody.Messages[0].Role != "user" || gotBody.Messages[0].Content != "tolong rapikan pesan ini" {
		t.Errorf("messages = %+v, want satu pesan user berisi prompt", gotBody.Messages)
	}
}

func TestGenerateRetrySekaliSaatServerError(t *testing.T) {
	var calls int32

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if atomic.AddInt32(&calls, 1) == 1 {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		io.WriteString(w, `{"choices":[{"message":{"content":"berhasil setelah retry"}}]}`)
	}))
	defer srv.Close()

	client := newTestClient(t, srv.URL, llm.Config{})

	got, err := client.Generate(context.Background(), "halo")
	if err != nil {
		t.Fatalf("Generate: %v", err)
	}
	if got != "berhasil setelah retry" {
		t.Errorf("hasil = %q", got)
	}
	if n := atomic.LoadInt32(&calls); n != 2 {
		t.Errorf("jumlah request = %d, want 2", n)
	}
}

func TestGenerateTidakRetrySaatClientError(t *testing.T) {
	var calls int32

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&calls, 1)
		w.WriteHeader(http.StatusBadRequest)
	}))
	defer srv.Close()

	client := newTestClient(t, srv.URL, llm.Config{})

	_, err := client.Generate(context.Background(), "halo")
	if err == nil {
		t.Fatal("Generate sukses, want error")
	}
	if !strings.Contains(err.Error(), "status 400") {
		t.Errorf("error = %v, want memuat status 400", err)
	}
	if n := atomic.LoadInt32(&calls); n != 1 {
		t.Errorf("jumlah request = %d, want 1", n)
	}
}

func TestGenerateTimeout(t *testing.T) {
	var calls int32

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&calls, 1)
		time.Sleep(200 * time.Millisecond)
		io.WriteString(w, `{"choices":[{"message":{"content":"terlambat"}}]}`)
	}))
	defer srv.Close()

	client := newTestClient(t, srv.URL, llm.Config{Timeout: 30 * time.Millisecond})

	_, err := client.Generate(context.Background(), "halo")
	if err == nil {
		t.Fatal("Generate sukses, want timeout")
	}
	if n := atomic.LoadInt32(&calls); n != 2 {
		t.Errorf("jumlah request = %d, want 2 (satu retry)", n)
	}
}

func TestGenerateResponsKosong(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, `{"choices":[]}`)
	}))
	defer srv.Close()

	client := newTestClient(t, srv.URL, llm.Config{})

	if _, err := client.Generate(context.Background(), "halo"); err == nil {
		t.Fatal("Generate sukses, want error respons kosong")
	}
}

func TestNewClientValidasi(t *testing.T) {
	tests := []struct {
		name string
		cfg  llm.Config
	}{
		{"API key kosong", llm.Config{Model: "m"}},
		{"model kosong", llm.Config{APIKey: "k"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := llm.NewClient(tt.cfg); err == nil {
				t.Error("NewClient sukses, want error")
			}
		})
	}
}
