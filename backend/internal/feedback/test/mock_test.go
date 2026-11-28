package feedback_test

import (
	"context"
	"fmt"

	"drafdulu/backend/internal/feedback"
)

// MockRepository memvalidasi hanya struktur Feedback (tanpa DB).
type MockRepository struct{}

func (m *MockRepository) Save(ctx context.Context, f feedback.Feedback) error {
	if f.DraftID == "" {
		return fmt.Errorf("feedback: draft_id wajib diisi")
	}
	if f.Rating != 1 && f.Rating != -1 {
		return fmt.Errorf("feedback: rating tidak valid")
	}
	return nil
}