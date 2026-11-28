package draft_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"drafdulu/backend/internal/draft"
)

func newTestService(llm *fakeLLM, repo *fakeRepo) draft.Service {
	return draft.NewService(
		repo,
		llm,
		"model-uji",
		func() time.Time { return jam(10) },
		func() string { return "id-uji" },
	)
}

func inputDosen() draft.CreateDraftInput {
	return draft.CreateDraftInput{
		Mode:       draft.ModeDosen,
		Input:      "Selamat pagi pak, saya mau bimbingan bab 3",
		Formality:  draft.FormalityNetral,
		Profile:    profilLengkap(),
		ClientTime: jam(10),
		Variant:    draft.VariantDefault,
	}
}

func TestCreateSukses(t *testing.T) {
	llm := &fakeLLM{output: `{"draft":"Selamat pagi, Bapak Dr. Budi. Saya Rani, NIM 2201234.","changes":[]}`}
	repo := &fakeRepo{}
	svc := newTestService(llm, repo)

	got, err := svc.Create(context.Background(), inputDosen())
	if err != nil {
		t.Fatalf("Create: %v", err)
	}

	if got.ID != "id-uji" || got.Model != "model-uji" {
		t.Errorf("metadata = id %q, model %q", got.ID, got.Model)
	}
	if got.Mode != draft.ModeDosen || got.Formality != draft.FormalityNetral {
		t.Errorf("mode/formality = %q/%q", got.Mode, got.Formality)
	}
	if got.Text != "Selamat pagi, Bapak Dr. Budi. Saya Rani, NIM 2201234." {
		t.Errorf("text = %q", got.Text)
	}
	if got.InputLen != len([]rune(inputDosen().Input)) {
		t.Errorf("input_len = %d", got.InputLen)
	}
	if len(got.Tips) != 0 {
		t.Errorf("tips = %+v, want kosong", got.Tips)
	}
	if len(repo.saved) != 1 {
		t.Fatalf("repo menyimpan %d draf, want 1", len(repo.saved))
	}
	if repo.saved[0].InputLen != got.InputLen || repo.saved[0].Mode != draft.ModeDosen {
		t.Errorf("metadata tersimpan = %+v", repo.saved[0])
	}

	prompt := llm.lastPrompt()
	for _, want := range []string{
		"# Mode Dosen",
		"## DATA",
		"- Nama: Rani",
		"- NIM: 2201234",
		"- Kelas: TI-3A",
		"- Nama dosen: Dr. Budi",
		"- Formalitas: netral",
		"- Waktu lokal: 2026-11-28T10:00:00+07:00",
		"## PESAN AWAL",
		inputDosen().Input,
	} {
		if !strings.Contains(prompt, want) {
			t.Errorf("prompt tidak memuat %q", want)
		}
	}
}

func TestCreateFallbackTeksMentah(t *testing.T) {
	llm := &fakeLLM{output: "Selamat pagi, Bapak. Saya Rani."}
	svc := newTestService(llm, &fakeRepo{})

	got, err := svc.Create(context.Background(), inputDosen())
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if got.Text != "Selamat pagi, Bapak. Saya Rani." {
		t.Errorf("text = %q", got.Text)
	}
	if got.Changes != nil {
		t.Errorf("changes = %v, want nil", got.Changes)
	}
}

func TestCreateParseJSONDalamCodeFence(t *testing.T) {
	llm := &fakeLLM{output: "```json\n{\"draft\":\"Halo, Pak.\",\"changes\":[\"Menambahkan salam\"]}\n```"}
	svc := newTestService(llm, &fakeRepo{})

	got, err := svc.Create(context.Background(), inputDosen())
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if got.Text != "Halo, Pak." {
		t.Errorf("text = %q", got.Text)
	}
	if len(got.Changes) != 1 || got.Changes[0] != "Menambahkan salam" {
		t.Errorf("changes = %v", got.Changes)
	}
}

func TestCreateVariantMenambahInstruksi(t *testing.T) {
	tests := []struct {
		name    string
		variant draft.Variant
		want    string
	}{
		{"shorter", draft.VariantShorter, "lebih singkat"},
		{"regenerate", draft.VariantRegenerate, "pendekatan dan susunan kalimat yang berbeda"},
		{"longer", draft.VariantLonger, "lebih lengkap"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			llm := &fakeLLM{output: `{"draft":"Halo","changes":[]}`}
			svc := newTestService(llm, &fakeRepo{})

			in := inputDosen()
			in.Variant = tt.variant
			if _, err := svc.Create(context.Background(), in); err != nil {
				t.Fatalf("Create: %v", err)
			}

			if prompt := llm.lastPrompt(); !strings.Contains(prompt, tt.want) {
				t.Errorf("prompt tidak memuat instruksi %q", tt.want)
			}
		})
	}
}

func TestCreateLLMGagal(t *testing.T) {
	llm := &fakeLLM{err: errors.New("koneksi putus")}
	repo := &fakeRepo{}
	svc := newTestService(llm, repo)

	_, err := svc.Create(context.Background(), inputDosen())
	if !errors.Is(err, draft.ErrUpstream) {
		t.Fatalf("error = %v, want ErrUpstream", err)
	}
	if len(repo.saved) != 0 {
		t.Errorf("repo menyimpan draf padahal LLM gagal")
	}
}

func TestCreateResponsKosong(t *testing.T) {
	llm := &fakeLLM{output: "   "}
	svc := newTestService(llm, &fakeRepo{})

	if _, err := svc.Create(context.Background(), inputDosen()); !errors.Is(err, draft.ErrUpstream) {
		t.Fatalf("error = %v, want ErrUpstream", err)
	}
}

func TestCreateModeBacaBalasanBelumDidukung(t *testing.T) {
	llm := &fakeLLM{output: `{"draft":"Halo","changes":[]}`}
	svc := newTestService(llm, &fakeRepo{})

	in := inputDosen()
	in.Mode = draft.ModeBacaBalasan

	if _, err := svc.Create(context.Background(), in); !errors.Is(err, draft.ErrUnsupportedMode) {
		t.Fatalf("error = %v, want ErrUnsupportedMode", err)
	}
	if llm.calls() != 0 {
		t.Errorf("LLM dipanggil %d kali, want 0", llm.calls())
	}
}

func TestCreateGantiPlaceholderDariProfil(t *testing.T) {
	llm := &fakeLLM{output: `{"draft":"Halo [nama], NIM [NIM], kelas [kelas], dosen [nama dosen].","changes":[]}`}
	svc := newTestService(llm, &fakeRepo{})

	got, err := svc.Create(context.Background(), inputDosen())
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	want := "Halo Rani, NIM 2201234, kelas TI-3A, dosen Dr. Budi."
	if got.Text != want {
		t.Errorf("text = %q, want %q", got.Text, want)
	}
}

func TestCreatePlaceholderTetapSaatProfilKosong(t *testing.T) {
	llm := &fakeLLM{output: `{"draft":"Halo [nama], NIM [NIM].","changes":[]}`}
	svc := newTestService(llm, &fakeRepo{})

	in := inputDosen()
	in.Profile = draft.Profile{}

	got, err := svc.Create(context.Background(), in)
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if got.Text != "Halo [nama], NIM [NIM]." {
		t.Errorf("text = %q, placeholder harus tetap", got.Text)
	}
}

func TestCreateRepoGagalTidakMenggagalkanDraf(t *testing.T) {
	llm := &fakeLLM{output: `{"draft":"Halo","changes":[]}`}
	repo := &fakeRepo{err: errors.New("db down")}
	svc := newTestService(llm, repo)

	got, err := svc.Create(context.Background(), inputDosen())
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if got.Text != "Halo" {
		t.Errorf("text = %q", got.Text)
	}
}

func TestCreateMenyertakanTipsEtika(t *testing.T) {
	llm := &fakeLLM{output: `{"draft":"Halo","changes":[]}`}
	svc := newTestService(llm, &fakeRepo{})

	in := inputDosen()
	in.Input = "P"
	in.Profile = draft.Profile{}
	in.ClientTime = jam(22)

	got, err := svc.Create(context.Background(), in)
	if err != nil {
		t.Fatalf("Create: %v", err)
	}

	want := []draft.TipCode{
		draft.TipOnlyPing,
		draft.TipLateHour,
		draft.TipMissingNIM,
		draft.TipMissingName,
		draft.TipNoGreeting,
	}
	if len(got.Tips) != len(want) {
		t.Fatalf("tips = %v, want %v", codesOf(got.Tips), want)
	}
	for i := range want {
		if got.Tips[i].Code != want[i] {
			t.Fatalf("tips = %v, want %v", codesOf(got.Tips), want)
		}
	}

	if prompt := llm.lastPrompt(); !strings.Contains(prompt, "- Catatan etika:") {
		t.Error("prompt tidak memuat catatan etika")
	}
}
