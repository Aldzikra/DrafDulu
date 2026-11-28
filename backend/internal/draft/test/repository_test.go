package draft_test

import (
	"context"
	"fmt"
	"testing"
	"time"

	"drafdulu/backend/internal/draft"
)

// MockRepository memvalidasi hanya struktur Draft (tanpa DB).
type MockRepository struct{}

func (m *MockRepository) Save(ctx context.Context, draft draft.Draft) error {
	// Validasi sekadar struktur wajib ada
	if draft.ID == "" {
		return fmt.Errorf("draft: id wajib diisi")
	}
	if !draft.Mode.Valid() {
		return fmt.Errorf("draft: mode tidak valid")
	}
	return nil
}

func TestMockRepositorySave(t *testing.T) {
	ctx := context.Background()

	repo := &MockRepository{}

	// Draft valid
	d := draft.Draft{
		ID:        "uuid-1",
		Mode:      draft.ModeDosen,
		Formality: draft.FormalityNetral,
		Text:      "Selamat pagi.",
		CreatedAt: time.Now().UTC(),
	}
	if err := repo.Save(ctx, d); err != nil {
		t.Fatalf("repo.Save valid = %v", err)
	}

	// Draft tanpa ID error
	d2 := draft.Draft{
		Mode:      draft.ModeDosen,
		Formality: draft.FormalityNetral,
		Text:      "Test",
	}
	if err := repo.Save(ctx, d2); err == nil {
		t.Error("repo.Save tanpa ID seharusnya error")
	}
}