package draft_test

import (
	"context"
	"sync"

	"drafdulu/backend/internal/draft"
)

type fakeLLM struct {
	mu      sync.Mutex
	output  string
	err     error
	prompts []string
}

func (f *fakeLLM) Generate(_ context.Context, prompt string) (string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.prompts = append(f.prompts, prompt)
	return f.output, f.err
}

func (f *fakeLLM) lastPrompt() string {
	f.mu.Lock()
	defer f.mu.Unlock()
	if len(f.prompts) == 0 {
		return ""
	}
	return f.prompts[len(f.prompts)-1]
}

func (f *fakeLLM) calls() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return len(f.prompts)
}

type fakeRepo struct {
	saved []draft.Draft
	err   error
}

func (f *fakeRepo) Save(_ context.Context, d draft.Draft) error {
	f.saved = append(f.saved, d)
	return f.err
}
