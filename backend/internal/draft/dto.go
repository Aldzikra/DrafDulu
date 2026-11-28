package draft

import (
	"strings"
	"time"
	"unicode/utf8"
)

// MaxInputRunes adalah batas panjang pesan awal dalam karakter (bukan byte).
const MaxInputRunes = 1000

// ValidationError menandai input request yang tidak valid.
type ValidationError struct {
	Field   string
	Message string
}

func (e *ValidationError) Error() string {
	return e.Message
}

// CreateDraftRequest adalah body POST /api/draft.
type CreateDraftRequest struct {
	Mode       string     `json:"mode"`
	Input      string     `json:"input"`
	Formality  string     `json:"formality"`
	Profile    ProfileDTO `json:"profile"`
	ClientTime string     `json:"client_time"`
	Variant    string     `json:"variant"`
}

// ProfileDTO adalah data profil opsional dari browser (localStorage).
type ProfileDTO struct {
	Nama  string `json:"nama"`
	NIM   string `json:"nim"`
	Kelas string `json:"kelas"`
	Dosen string `json:"dosen"`
}

// CreateDraftInput adalah request yang sudah divalidasi dan dinormalisasi.
type CreateDraftInput struct {
	Mode       Mode
	Input      string
	Formality  Formality
	Profile    Profile
	ClientTime time.Time
	Variant    Variant
}

// Validate memeriksa request dan mengembalikan input yang siap dipakai service.
func (r CreateDraftRequest) Validate() (CreateDraftInput, error) {
	mode := Mode(strings.TrimSpace(r.Mode))
	if mode == "" {
		return CreateDraftInput{}, &ValidationError{Field: "mode", Message: "mode wajib diisi"}
	}
	if !mode.Valid() {
		return CreateDraftInput{}, &ValidationError{Field: "mode", Message: "mode tidak dikenal"}
	}

	input := strings.TrimSpace(r.Input)
	if input == "" {
		return CreateDraftInput{}, &ValidationError{Field: "input", Message: "input wajib diisi"}
	}
	if utf8.RuneCountInString(input) > MaxInputRunes {
		return CreateDraftInput{}, &ValidationError{
			Field:   "input",
			Message: "input maksimal 1000 karakter",
		}
	}

	formality := Formality(strings.TrimSpace(r.Formality))
	if formality == "" {
		formality = FormalityNetral
	} else if !formality.Valid() {
		return CreateDraftInput{}, &ValidationError{Field: "formality", Message: "formality tidak dikenal"}
	}

	variant := Variant(strings.TrimSpace(r.Variant))
	if variant == "" {
		variant = VariantDefault
	} else if !variant.Valid() {
		return CreateDraftInput{}, &ValidationError{Field: "variant", Message: "variant tidak dikenal"}
	}

	var clientTime time.Time
	if s := strings.TrimSpace(r.ClientTime); s != "" {
		parsed, err := time.Parse(time.RFC3339, s)
		if err != nil {
			return CreateDraftInput{}, &ValidationError{
				Field:   "client_time",
				Message: "client_time harus format RFC3339",
			}
		}
		clientTime = parsed
	}

	return CreateDraftInput{
		Mode:       mode,
		Input:      input,
		Formality:  formality,
		Profile:    r.Profile.toModel(),
		ClientTime: clientTime,
		Variant:    variant,
	}, nil
}

func (p ProfileDTO) toModel() Profile {
	return Profile{
		Nama:  strings.TrimSpace(p.Nama),
		NIM:   strings.TrimSpace(p.NIM),
		Kelas: strings.TrimSpace(p.Kelas),
		Dosen: strings.TrimSpace(p.Dosen),
	}
}

// CreateDraftResponse adalah body respons POST /api/draft.
type CreateDraftResponse struct {
	DraftID string   `json:"draft_id"`
	Draft   string   `json:"draft"`
	Tips    []TipDTO `json:"tips"`
	Changes []string `json:"changes"`
}

// TipDTO adalah satu catatan etika pada respons.
type TipDTO struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

// NewCreateDraftResponse mengubah model Draft menjadi response JSON.
func NewCreateDraftResponse(d Draft) CreateDraftResponse {
	tips := make([]TipDTO, 0, len(d.Tips))
	for _, tip := range d.Tips {
		tips = append(tips, TipDTO{Code: string(tip.Code), Message: tip.Message})
	}

	changes := d.Changes
	if changes == nil {
		changes = []string{}
	}

	return CreateDraftResponse{
		DraftID: d.ID,
		Draft:   d.Text,
		Tips:    tips,
		Changes: changes,
	}
}
