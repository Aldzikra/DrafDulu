package draft

import (
	"regexp"
	"strings"
	"time"
)

var greetingPattern = regexp.MustCompile(`(?i)\b(selamat|assalamualaikum|assalam|salam|halo|hai|hello|hi|hey|dear|greetings|good\s+(morning|afternoon|evening)|pagi|siang|sore|malam|morning|afternoon|evening)\b`)

// CekEtika menjalankan aturan etika deterministik terhadap pesan awal pengguna.
// Hasilnya berupa daftar tip yang relevan, tanpa memanggil LLM.
func CekEtika(input string, profile Profile, clientTime time.Time, mode Mode) []Tip {
	normalized := normalize(input)
	tips := make([]Tip, 0, 5)

	if isOnlyPing(normalized) {
		tips = append(tips, Tip{
			Code:    TipOnlyPing,
			Message: `Pesan cuma "P" kurang jelas. Tulis langsung apa yang kamu butuhkan.`,
		})
	}

	if mode == ModeDosen && !clientTime.IsZero() && isLateHour(clientTime.Hour()) {
		tips = append(tips, Tip{
			Code:    TipLateHour,
			Message: "Sudah lewat jam 21.00. Pertimbangkan kirim besok pagi agar tidak mengganggu.",
		})
	}

	if mode == ModeDosen && strings.TrimSpace(profile.NIM) == "" {
		tips = append(tips, Tip{
			Code:    TipMissingNIM,
			Message: "NIM belum diisi di profil. Lengkapi supaya dosen mudah mengenali kamu.",
		})
	}

	if mode == ModeDosen && strings.TrimSpace(profile.Nama) == "" {
		tips = append(tips, Tip{
			Code:    TipMissingName,
			Message: "Nama belum diisi di profil. Lengkapi supaya draf otomatis memakai namamu.",
		})
	}

	if mode == ModeDosen && !hasGreeting(normalized) {
		tips = append(tips, Tip{
			Code:    TipNoGreeting,
			Message: "Pesan belum ada salam pembuka. Mulai dengan salam yang sopan.",
		})
	}

	return tips
}

func normalize(input string) string {
	lower := strings.ToLower(strings.TrimSpace(input))
	return strings.TrimRight(lower, ".!?, ")
}

func isOnlyPing(normalized string) bool {
	switch normalized {
	case "p", "ping", "pp", "p p":
		return true
	default:
		return false
	}
}

func isLateHour(hour int) bool {
	return hour >= 21 || hour < 6
}

func hasGreeting(normalized string) bool {
	return greetingPattern.MatchString(normalized)
}
