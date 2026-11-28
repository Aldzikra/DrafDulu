package draft_test

import (
	"testing"
	"time"

	"drafdulu/backend/internal/draft"
)

var wib = time.FixedZone("WIB", 7*60*60)

func jam(hour int) time.Time {
	return time.Date(2026, 11, 28, hour, 0, 0, 0, wib)
}

func profilLengkap() draft.Profile {
	return draft.Profile{Nama: "Rani", NIM: "2201234", Kelas: "TI-3A", Dosen: "Dr. Budi"}
}

func codesOf(tips []draft.Tip) []draft.TipCode {
	codes := make([]draft.TipCode, 0, len(tips))
	for _, tip := range tips {
		codes = append(codes, tip.Code)
	}
	return codes
}

func assertCodes(t *testing.T, got []draft.Tip, want []draft.TipCode) {
	t.Helper()

	gotCodes := codesOf(got)
	if len(gotCodes) != len(want) {
		t.Fatalf("kode tip = %v, want %v", gotCodes, want)
	}
	for i := range want {
		if gotCodes[i] != want[i] {
			t.Fatalf("kode tip = %v, want %v", gotCodes, want)
		}
	}
	for _, tip := range got {
		if tip.Message == "" {
			t.Errorf("tip %s tidak punya pesan", tip.Code)
		}
	}
}

func TestCekEtika(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		profile  draft.Profile
		clientAt time.Time
		mode     draft.Mode
		want     []draft.TipCode
	}{
		{
			name:     "pesan cuma P memunculkan ONLY_PING",
			input:    "P",
			profile:  profilLengkap(),
			clientAt: jam(10),
			mode:     draft.ModeMahasiswa,
			want:     []draft.TipCode{draft.TipOnlyPing},
		},
		{
			name:     "ping dengan huruf kecil memunculkan ONLY_PING",
			input:    "ping",
			profile:  profilLengkap(),
			clientAt: jam(10),
			mode:     draft.ModeDosen,
			want:     []draft.TipCode{draft.TipOnlyPing, draft.TipNoGreeting},
		},
		{
			name:     "lewat jam 21 memunculkan LATE_HOUR",
			input:    "Selamat malam, Pak Budi. Saya Rani, NIM 2201234. Mohon izin bertanya.",
			profile:  profilLengkap(),
			clientAt: jam(22),
			mode:     draft.ModeDosen,
			want:     []draft.TipCode{draft.TipLateHour},
		},
		{
			name:     "dini hari memunculkan LATE_HOUR",
			input:    "Selamat pagi, Pak Budi. Saya Rani, NIM 2201234.",
			profile:  profilLengkap(),
			clientAt: jam(5),
			mode:     draft.ModeDosen,
			want:     []draft.TipCode{draft.TipLateHour},
		},
		{
			name:     "jam 20 tidak memunculkan LATE_HOUR",
			input:    "Selamat malam, Pak Budi. Saya Rani, NIM 2201234.",
			profile:  profilLengkap(),
			clientAt: jam(20),
			mode:     draft.ModeDosen,
			want:     nil,
		},
		{
			name:     "profil tanpa NIM memunculkan MISSING_NIM",
			input:    "Selamat pagi, Pak Budi. Saya Rani.",
			profile:  draft.Profile{Nama: "Rani"},
			clientAt: jam(10),
			mode:     draft.ModeDosen,
			want:     []draft.TipCode{draft.TipMissingNIM},
		},
		{
			name:     "profil tanpa nama memunculkan MISSING_NAME",
			input:    "Selamat pagi, Pak Budi. Saya mahasiswa TI-3A, NIM 2201234.",
			profile:  draft.Profile{NIM: "2201234"},
			clientAt: jam(10),
			mode:     draft.ModeDosen,
			want:     []draft.TipCode{draft.TipMissingName},
		},
		{
			name:     "tanpa salam memunculkan NO_GREETING",
			input:    "Pak mau bimbingan bab 3 kapan bisa",
			profile:  profilLengkap(),
			clientAt: jam(10),
			mode:     draft.ModeDosen,
			want:     []draft.TipCode{draft.TipNoGreeting},
		},
		{
			name:     "salam assalamualaikum dianggap ada salam",
			input:    "Assalamualaikum Pak, saya Rani NIM 2201234.",
			profile:  profilLengkap(),
			clientAt: jam(10),
			mode:     draft.ModeDosen,
			want:     nil,
		},
		{
			name:     "mode mahasiswa tidak memakai aturan identitas dan jam",
			input:    "P",
			profile:  draft.Profile{},
			clientAt: jam(22),
			mode:     draft.ModeMahasiswa,
			want:     []draft.TipCode{draft.TipOnlyPing},
		},
		{
			name:     "waktu kosong tidak memunculkan LATE_HOUR",
			input:    "Selamat pagi, Pak Budi. Saya Rani, NIM 2201234.",
			profile:  profilLengkap(),
			clientAt: time.Time{},
			mode:     draft.ModeDosen,
			want:     nil,
		},
		{
			name:     "profil lengkap dan salam tidak memunculkan tip",
			input:    "Selamat pagi, Pak Budi. Saya Rani, NIM 2201234, ingin bertanya soal tugas.",
			profile:  profilLengkap(),
			clientAt: jam(9),
			mode:     draft.ModeDosen,
			want:     nil,
		},
		{
			name:     "salam bahasa Inggris dianggap ada salam",
			input:    "Good morning, Dr. Budi. I am Rani, NIM 2201234.",
			profile:  profilLengkap(),
			clientAt: jam(10),
			mode:     draft.ModeDosen,
			want:     nil,
		},
		{
			name:     "hi dianggap salam",
			input:    "Hi Prof, can we meet tomorrow?",
			profile:  profilLengkap(),
			clientAt: jam(10),
			mode:     draft.ModeDosen,
			want:     nil,
		},
		{
			name:     "tanpa salam bahasa Inggris memunculkan NO_GREETING",
			input:    "Can we meet tomorrow to discuss chapter 3?",
			profile:  profilLengkap(),
			clientAt: jam(10),
			mode:     draft.ModeDosen,
			want:     []draft.TipCode{draft.TipNoGreeting},
		},
		{
			name:     "kata this tidak salah dianggap sapaan hi",
			input:    "This is Rani, NIM 2201234.",
			profile:  profilLengkap(),
			clientAt: jam(10),
			mode:     draft.ModeDosen,
			want:     []draft.TipCode{draft.TipNoGreeting},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := draft.CekEtika(tt.input, tt.profile, tt.clientAt, tt.mode)
			assertCodes(t, got, tt.want)
		})
	}
}
