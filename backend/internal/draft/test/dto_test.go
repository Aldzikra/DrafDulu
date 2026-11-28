package draft_test

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	"drafdulu/backend/internal/draft"
)

func TestCreateDraftRequestValidate(t *testing.T) {
	tests := []struct {
		name         string
		req          draft.CreateDraftRequest
		wantErrField string
		check        func(t *testing.T, in draft.CreateDraftInput)
	}{
		{
			name: "request minimal memakai default",
			req:  draft.CreateDraftRequest{Mode: "dosen", Input: "  halo pak  "},
			check: func(t *testing.T, in draft.CreateDraftInput) {
				t.Helper()
				if in.Mode != draft.ModeDosen {
					t.Errorf("mode = %q", in.Mode)
				}
				if in.Input != "halo pak" {
					t.Errorf("input = %q, want sudah di-trim", in.Input)
				}
				if in.Formality != draft.FormalityNetral {
					t.Errorf("formality = %q, want netral", in.Formality)
				}
				if in.Variant != draft.VariantDefault {
					t.Errorf("variant = %q, want default", in.Variant)
				}
				if !in.ClientTime.IsZero() {
					t.Errorf("client_time = %v, want zero", in.ClientTime)
				}
			},
		},
		{
			name: "request lengkap diparse",
			req: draft.CreateDraftRequest{
				Mode:       "dosen",
				Input:      "mau bimbingan",
				Formality:  "formal",
				Variant:    "shorter",
				ClientTime: "2026-11-28T22:15:00+07:00",
				Profile: draft.ProfileDTO{
					Nama:  " Rani ",
					NIM:   " 2201234 ",
					Kelas: "TI-3A",
					Dosen: "Dr. Budi",
				},
			},
			check: func(t *testing.T, in draft.CreateDraftInput) {
				t.Helper()
				if in.Formality != draft.FormalityFormal {
					t.Errorf("formality = %q", in.Formality)
				}
				if in.Variant != draft.VariantShorter {
					t.Errorf("variant = %q", in.Variant)
				}
				if got := in.ClientTime.Format(time.RFC3339); got != "2026-11-28T22:15:00+07:00" {
					t.Errorf("client_time = %q", got)
				}
				if in.Profile.Nama != "Rani" || in.Profile.NIM != "2201234" {
					t.Errorf("profil = %+v, want sudah di-trim", in.Profile)
				}
			},
		},
		{
			name:         "mode kosong",
			req:          draft.CreateDraftRequest{Input: "halo"},
			wantErrField: "mode",
		},
		{
			name:         "mode tidak dikenal",
			req:          draft.CreateDraftRequest{Mode: "email", Input: "halo"},
			wantErrField: "mode",
		},
		{
			name:         "input kosong",
			req:          draft.CreateDraftRequest{Mode: "dosen"},
			wantErrField: "input",
		},
		{
			name:         "input hanya spasi",
			req:          draft.CreateDraftRequest{Mode: "dosen", Input: "   "},
			wantErrField: "input",
		},
		{
			name: "input 1000 karakter diterima",
			req:  draft.CreateDraftRequest{Mode: "dosen", Input: strings.Repeat("a", 1000)},
			check: func(t *testing.T, in draft.CreateDraftInput) {
				t.Helper()
				if len(in.Input) != 1000 {
					t.Errorf("panjang input = %d", len(in.Input))
				}
			},
		},
		{
			name:         "input 1001 karakter ditolak",
			req:          draft.CreateDraftRequest{Mode: "dosen", Input: strings.Repeat("a", 1001)},
			wantErrField: "input",
		},
		{
			name: "batas dihitung per karakter bukan byte",
			req:  draft.CreateDraftRequest{Mode: "dosen", Input: strings.Repeat("é", 1000)},
			check: func(t *testing.T, in draft.CreateDraftInput) {
				t.Helper()
				if len(in.Input) != 2000 {
					t.Errorf("panjang byte = %d, want 2000", len(in.Input))
				}
			},
		},
		{
			name:         "formality tidak dikenal",
			req:          draft.CreateDraftRequest{Mode: "dosen", Input: "halo", Formality: "kaku"},
			wantErrField: "formality",
		},
		{
			name:         "variant tidak dikenal",
			req:          draft.CreateDraftRequest{Mode: "dosen", Input: "halo", Variant: "lebih_panjang"},
			wantErrField: "variant",
		},
		{
			name:         "client_time bukan RFC3339",
			req:          draft.CreateDraftRequest{Mode: "dosen", Input: "halo", ClientTime: "28-11-2026 22:15"},
			wantErrField: "client_time",
		},
		{
			name: "mode baca balasan diterima",
			req:  draft.CreateDraftRequest{Mode: "baca_balasan", Input: "ok nanti temui saya"},
			check: func(t *testing.T, in draft.CreateDraftInput) {
				t.Helper()
				if in.Mode != draft.ModeBacaBalasan {
					t.Errorf("mode = %q", in.Mode)
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			in, err := tt.req.Validate()

			if tt.wantErrField != "" {
				if err == nil {
					t.Fatal("Validate sukses, want error")
				}
				var ve *draft.ValidationError
				if !errors.As(err, &ve) {
					t.Fatalf("error = %T, want *ValidationError", err)
				}
				if ve.Field != tt.wantErrField {
					t.Errorf("field = %q, want %q", ve.Field, tt.wantErrField)
				}
				return
			}

			if err != nil {
				t.Fatalf("Validate: %v", err)
			}
			if tt.check != nil {
				tt.check(t, in)
			}
		})
	}
}

func TestNewCreateDraftResponse(t *testing.T) {
	d := draft.Draft{
		ID:   "id-1",
		Text: "Selamat malam, Pak.",
		Tips: []draft.Tip{
			{Code: draft.TipLateHour, Message: "Sudah lewat jam 21.00."},
		},
		Changes: []string{"Menambahkan sapaan"},
	}

	resp := draft.NewCreateDraftResponse(d)
	if resp.DraftID != "id-1" || resp.Draft != d.Text {
		t.Errorf("response = %+v", resp)
	}
	if len(resp.Tips) != 1 || resp.Tips[0].Code != "LATE_HOUR" {
		t.Errorf("tips = %+v", resp.Tips)
	}
	if len(resp.Changes) != 1 || resp.Changes[0] != "Menambahkan sapaan" {
		t.Errorf("changes = %+v", resp.Changes)
	}
}

func TestCreateDraftResponseKosongTetapArray(t *testing.T) {
	body, err := json.Marshal(draft.NewCreateDraftResponse(draft.Draft{ID: "id-2", Text: "halo"}))
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}

	got := string(body)
	if !strings.Contains(got, `"tips":[]`) {
		t.Errorf("tips kosong harus [], body = %s", got)
	}
	if !strings.Contains(got, `"changes":[]`) {
		t.Errorf("changes kosong harus [], body = %s", got)
	}
}
