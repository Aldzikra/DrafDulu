package draft

import "time"

// Mode adalah konteks penyusunan pesan.
type Mode string

const (
	ModeDosen       Mode = "dosen"
	ModeMahasiswa   Mode = "mahasiswa"
	ModePengumuman  Mode = "pengumuman"
	ModePerbaiki    Mode = "perbaiki"
	ModeBacaBalasan Mode = "baca_balasan"
)

// Valid melaporkan apakah mode termasuk mode yang didukung.
func (m Mode) Valid() bool {
	switch m {
	case ModeDosen, ModeMahasiswa, ModePengumuman, ModePerbaiki, ModeBacaBalasan:
		return true
	default:
		return false
	}
}

// Formality adalah tingkat formalitas pesan.
type Formality string

const (
	FormalitySantai Formality = "santai"
	FormalityNetral Formality = "netral"
	FormalityFormal Formality = "formal"
)

// Valid melaporkan apakah tingkat formalitas didukung.
func (f Formality) Valid() bool {
	switch f {
	case FormalitySantai, FormalityNetral, FormalityFormal:
		return true
	default:
		return false
	}
}

// Variant adalah instruksi tambahan saat membuat ulang draf.
type Variant string

const (
	VariantDefault    Variant = "default"
	VariantShorter    Variant = "shorter"
	VariantRegenerate Variant = "regenerate"
	VariantLonger     Variant = "longer"
)

// Valid melaporkan apakah variant didukung.
func (v Variant) Valid() bool {
	switch v {
	case VariantDefault, VariantShorter, VariantRegenerate, VariantLonger:
		return true
	default:
		return false
	}
}

// Profile adalah data opsional pengguna yang dipakai menyusun pesan.
type Profile struct {
	Nama  string
	NIM   string
	Kelas string
	Dosen string
} // TipCode adalah kode aturan etika yang dilanggar.
type TipCode string

const (
	TipOnlyPing    TipCode = "ONLY_PING"
	TipLateHour    TipCode = "LATE_HOUR"
	TipMissingNIM  TipCode = "MISSING_NIM"
	TipMissingName TipCode = "MISSING_NAME"
	TipNoGreeting  TipCode = "NO_GREETING"
)

// Tip adalah satu catatan etika yang ditampilkan ke pengguna.
type Tip struct {
	Code    TipCode
	Message string
}

// Draft adalah hasil penyusunan pesan beserta metadata untuk penyimpanan.
type Draft struct {
	ID        string
	Mode      Mode
	Formality Formality
	Text      string
	Tips      []Tip
	Changes   []string
	InputLen  int
	LatencyMS int
	Model     string
	CreatedAt time.Time
}
