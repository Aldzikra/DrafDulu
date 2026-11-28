package draft

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"drafdulu/backend/prompts"
)

var (
	// ErrUpstream menandai kegagalan layanan LLM.
	ErrUpstream = errors.New("draft: layanan LLM gagal")
	// ErrUnsupportedMode menandai mode yang belum punya prompt.
	ErrUnsupportedMode = errors.New("draft: mode belum didukung")
)

// LLMClient adalah dependensi LLM yang dipakai fitur draft.
type LLMClient interface {
	Generate(ctx context.Context, prompt string) (string, error)
}

// Service berisi logika bisnis pembuatan draf.
type Service interface {
	Create(ctx context.Context, in CreateDraftInput) (Draft, error)
}

type service struct {
	repo  Repository
	llm   LLMClient
	model string
	clock func() time.Time
	newID func() string
}

// NewService merakit service draft dengan dependensi yang bisa diganti saat test.
func NewService(repo Repository, llm LLMClient, model string, clock func() time.Time, newID func() string) Service {
	return &service{
		repo:  repo,
		llm:   llm,
		model: model,
		clock: clock,
		newID: newID,
	}
}

// Create menyusun prompt, memanggil LLM, lalu mem-parse hasilnya menjadi Draft.
func (s *service) Create(ctx context.Context, in CreateDraftInput) (Draft, error) {
	if in.Mode == ModeBacaBalasan {
		return Draft{}, ErrUnsupportedMode
	}

	system, err := prompts.Get(string(in.Mode))
	if err != nil {
		return Draft{}, fmt.Errorf("%w: %v", ErrUnsupportedMode, err)
	}

	tips := CekEtika(in.Input, in.Profile, in.ClientTime, in.Mode)
	prompt := buildPrompt(system, in, tips)

	start := s.clock()
	raw, err := s.llm.Generate(ctx, prompt)
	if err != nil {
		return Draft{}, fmt.Errorf("%w: %v", ErrUpstream, err)
	}

	out, err := parseLLMOutput(raw)
	if err != nil {
		return Draft{}, fmt.Errorf("%w: %v", ErrUpstream, err)
	}

	text := applyProfile(strings.TrimSpace(out.Draft), in.Profile)
	if text == "" {
		return Draft{}, fmt.Errorf("%w: respons kosong", ErrUpstream)
	}

	createdAt := s.clock()
	draft := Draft{
		ID:        s.newID(),
		Mode:      in.Mode,
		Formality: in.Formality,
		Text:      text,
		Tips:      tips,
		Changes:   out.Changes,
		InputLen:  utf8.RuneCountInString(in.Input),
		LatencyMS: int(createdAt.Sub(start).Milliseconds()),
		Model:     s.model,
		CreatedAt: createdAt,
	}

	// Metadata hanya untuk analitik; kegagalan simpan tidak menggagalkan draf.
	_ = s.repo.Save(ctx, draft)

	return draft, nil
}

func buildPrompt(system string, in CreateDraftInput, tips []Tip) string {
	var b strings.Builder
	b.WriteString(strings.TrimSpace(system))
	b.WriteString("\n\n## DATA\n")

	writeField := func(label, value string) {
		if v := strings.TrimSpace(value); v != "" {
			fmt.Fprintf(&b, "- %s: %s\n", label, v)
		}
	}
	writeField("Nama", in.Profile.Nama)
	writeField("NIM", in.Profile.NIM)
	writeField("Kelas", in.Profile.Kelas)
	writeField("Nama dosen", in.Profile.Dosen)
	writeField("Formalitas", string(in.Formality))
	if !in.ClientTime.IsZero() {
		writeField("Waktu lokal", in.ClientTime.Format(time.RFC3339))
	}
	writeField("Variasi", string(in.Variant))

	if len(tips) > 0 {
		b.WriteString("- Catatan etika: ")
		for i, tip := range tips {
			if i > 0 {
				b.WriteString("; ")
			}
			b.WriteString(tip.Message)
		}
		b.WriteString("\n")
	}

	switch in.Variant {
	case VariantShorter:
		b.WriteString("\n## INSTRUKSI TAMBAHAN\nBuat draf yang lebih singkat, tetapi tetap sopan dan memuat informasi penting.\n")
	case VariantLonger:
		b.WriteString("\n## INSTRUKSI TAMBAHAN\nBuat draf yang lebih lengkap: kembangkan poin yang singkat menjadi kalimat utuh dan jelas, tanpa menambah fakta baru (pakai placeholder seperti [tanggal] bila perlu), tetap sopan dan tidak bertele-tele.\n")
	case VariantRegenerate:
		b.WriteString("\n## INSTRUKSI TAMBAHAN\nBuat ulang dengan pendekatan dan susunan kalimat yang berbeda, tetap sopan dan sesuai konteks.\n")
	}

	b.WriteString("\n## PESAN AWAL\n")
	b.WriteString(in.Input)
	b.WriteString("\n")

	return b.String()
}

type llmOutput struct {
	Draft   string   `json:"draft"`
	Changes []string `json:"changes"`
}

func parseLLMOutput(raw string) (llmOutput, error) {
	trimmed := stripCodeFence(strings.TrimSpace(raw))
	if trimmed == "" {
		return llmOutput{}, errors.New("respons kosong")
	}

	var out llmOutput
	if err := json.Unmarshal([]byte(trimmed), &out); err == nil && strings.TrimSpace(out.Draft) != "" {
		return out, nil
	}

	if start, end := strings.Index(trimmed, "{"), strings.LastIndex(trimmed, "}"); start >= 0 && end > start {
		if err := json.Unmarshal([]byte(trimmed[start:end+1]), &out); err == nil && strings.TrimSpace(out.Draft) != "" {
			return out, nil
		}
	}

	// Fallback: model tidak mengembalikan JSON; pakai teks mentah.
	return llmOutput{Draft: trimmed}, nil
}

func stripCodeFence(s string) string {
	if !strings.HasPrefix(s, "```") {
		return s
	}
	if idx := strings.Index(s, "\n"); idx >= 0 {
		s = s[idx+1:]
	}
	s = strings.TrimSuffix(strings.TrimSpace(s), "```")
	return strings.TrimSpace(s)
}

func applyProfile(text string, p Profile) string {
	pairs := make([]string, 0, 20)
	add := func(placeholder, value string) {
		if value != "" {
			pairs = append(pairs, placeholder, value)
		}
	}

	add("[NAMA]", p.Nama)
	add("[Nama]", p.Nama)
	add("[nama]", p.Nama)
	add("[NIM]", p.NIM)
	add("[nim]", p.NIM)
	add("[KELAS]", p.Kelas)
	add("[Kelas]", p.Kelas)
	add("[kelas]", p.Kelas)
	add("[NAMA DOSEN]", p.Dosen)
	add("[Nama Dosen]", p.Dosen)
	add("[nama dosen]", p.Dosen)
	add("[DOSEN]", p.Dosen)
	add("[dosen]", p.Dosen)

	if len(pairs) == 0 {
		return text
	}
	return strings.NewReplacer(pairs...).Replace(text)
}
