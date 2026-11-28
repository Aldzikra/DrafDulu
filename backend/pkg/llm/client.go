// Package llm adalah client provider LLM (OpenAI-compatible chat completions).
package llm

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

const (
	DefaultBaseURL    = "https://api.openai.com/v1"
	DefaultTimeout    = 15 * time.Second
	DefaultRetryDelay = 500 * time.Millisecond

	maxResponseBytes = 1 << 20
)

// Config mengatur client LLM.
type Config struct {
	APIKey     string
	BaseURL    string
	Model      string
	Timeout    time.Duration // default 15 dtk
	RetryDelay time.Duration // 0 = default 500 ms, negatif = tanpa jeda
	HTTPClient *http.Client
}

// Client memanggil endpoint chat completions yang kompatibel dengan OpenAI.
type Client struct {
	apiKey     string
	baseURL    string
	model      string
	timeout    time.Duration
	retryDelay time.Duration
	http       *http.Client
}

// NewClient memvalidasi konfigurasi dan membuat client.
func NewClient(cfg Config) (*Client, error) {
	if strings.TrimSpace(cfg.APIKey) == "" {
		return nil, fmt.Errorf("llm: API key kosong")
	}
	if strings.TrimSpace(cfg.Model) == "" {
		return nil, fmt.Errorf("llm: model kosong")
	}

	baseURL := strings.TrimRight(cfg.BaseURL, "/")
	if baseURL == "" {
		baseURL = DefaultBaseURL
	}

	timeout := cfg.Timeout
	if timeout <= 0 {
		timeout = DefaultTimeout
	}

	retryDelay := cfg.RetryDelay
	switch {
	case retryDelay == 0:
		retryDelay = DefaultRetryDelay
	case retryDelay < 0:
		retryDelay = 0
	}

	httpClient := cfg.HTTPClient
	if httpClient == nil {
		httpClient = &http.Client{}
	}

	return &Client{
		apiKey:     cfg.APIKey,
		baseURL:    baseURL,
		model:      cfg.Model,
		timeout:    timeout,
		retryDelay: retryDelay,
		http:       httpClient,
	}, nil
}

// Generate mengirim prompt dan mengembalikan teks draf. Satu kali retry untuk
// error jaringan, status 429, atau 5xx.
func (c *Client) Generate(ctx context.Context, prompt string) (string, error) {
	if strings.TrimSpace(prompt) == "" {
		return "", fmt.Errorf("llm: prompt kosong")
	}

	var lastErr error
	for attempt := 0; attempt < 2; attempt++ {
		if attempt > 0 && c.retryDelay > 0 {
			select {
			case <-ctx.Done():
				return "", fmt.Errorf("llm: %w", ctx.Err())
			case <-time.After(c.retryDelay):
			}
		}

		out, retryable, err := c.do(ctx, prompt)
		if err == nil {
			return out, nil
		}

		lastErr = err
		if !retryable {
			break
		}
	}

	return "", lastErr
}

func (c *Client) do(ctx context.Context, prompt string) (string, bool, error) {
	reqCtx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()

	body, err := json.Marshal(chatRequest{
		Model: c.model,
		Messages: []chatMessage{
			{Role: "user", Content: prompt},
		},
		Temperature: 0.7,
	})
	if err != nil {
		return "", false, fmt.Errorf("llm: encode permintaan: %w", err)
	}

	req, err := http.NewRequestWithContext(reqCtx, http.MethodPost, c.baseURL+"/chat/completions", bytes.NewReader(body))
	if err != nil {
		return "", false, fmt.Errorf("llm: buat permintaan: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+c.apiKey)

	resp, err := c.http.Do(req)
	if err != nil {
		if ctx.Err() != nil {
			return "", false, fmt.Errorf("llm: %w", err)
		}
		return "", true, fmt.Errorf("llm: kirim permintaan: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		retryable := resp.StatusCode >= 500 || resp.StatusCode == http.StatusTooManyRequests
		return "", retryable, fmt.Errorf("llm: status %d", resp.StatusCode)
	}

	var payload chatResponse
	if err := json.NewDecoder(io.LimitReader(resp.Body, maxResponseBytes)).Decode(&payload); err != nil {
		return "", true, fmt.Errorf("llm: decode respons: %w", err)
	}
	if len(payload.Choices) == 0 || strings.TrimSpace(payload.Choices[0].Message.Content) == "" {
		return "", true, fmt.Errorf("llm: respons kosong")
	}

	return strings.TrimSpace(payload.Choices[0].Message.Content), false, nil
}

type chatRequest struct {
	Model       string        `json:"model"`
	Messages    []chatMessage `json:"messages"`
	Temperature float64       `json:"temperature"`
}

type chatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type chatResponse struct {
	Choices []struct {
		Message chatMessage `json:"message"`
	} `json:"choices"`
}
