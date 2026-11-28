package draft_test

import (
	"testing"

	"drafdulu/backend/internal/draft"
)

func TestModeValid(t *testing.T) {
	tests := []struct {
		name string
		mode draft.Mode
		want bool
	}{
		{"mode dosen", draft.ModeDosen, true},
		{"mode mahasiswa", draft.ModeMahasiswa, true},
		{"mode pengumuman", draft.ModePengumuman, true},
		{"mode perbaiki", draft.ModePerbaiki, true},
		{"mode baca balasan", draft.ModeBacaBalasan, true},
		{"mode kosong", "", false},
		{"mode tidak dikenal", "email", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.mode.Valid(); got != tt.want {
				t.Errorf("Valid() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestFormalityValid(t *testing.T) {
	tests := []struct {
		name      string
		formality draft.Formality
		want      bool
	}{
		{"santai", draft.FormalitySantai, true},
		{"netral", draft.FormalityNetral, true},
		{"formal", draft.FormalityFormal, true},
		{"kosong", "", false},
		{"tidak dikenal", "kaku", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.formality.Valid(); got != tt.want {
				t.Errorf("Valid() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestVariantValid(t *testing.T) {
	tests := []struct {
		name    string
		variant draft.Variant
		want    bool
	}{
		{"default", draft.VariantDefault, true},
		{"shorter", draft.VariantShorter, true},
		{"regenerate", draft.VariantRegenerate, true},
		{"longer", draft.VariantLonger, true},
		{"kosong", "", false},
		{"tidak dikenal", "lebih_panjang", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.variant.Valid(); got != tt.want {
				t.Errorf("Valid() = %v, want %v", got, tt.want)
			}
		})
	}
}
