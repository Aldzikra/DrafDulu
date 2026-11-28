# Scope MVP — DrafDulu

Target: bisa dipakai 10 penguji dalam **7 hari**. Prinsip: satu layar, tanpa login, deploy murah.

## ✅ Masuk MVP (Must)

| # | Fitur | Kriteria selesai |
|---|---|---|
| M1 | Pilih mode: Dosen, Mahasiswa, Pengumuman, Perbaiki | 4 tab/segmen, mode tersimpan saat refresh |
| M2 | Input teks bebas, Indonesia atau Inggris (maks 1.000 karakter) | Validasi panjang, counter karakter |
| M3 | Generate draf via LLM | Respon ≤5 dtk p50; error ramah bila gagal |
| M4 | Profil opsional (nama, NIM, kelas, nama dosen) | Tersimpan di localStorage, dipakai otomatis di Mode Dosen |
| M5 | Catatan etika | Mode Dosen menampilkan ≥1 tips relevan (mis. jam kirim, identitas kurang) |
| M6 | Salin | Salin 1 klik (tombol *Buka di WhatsApp* dihapus di revisi Phase 2) |
| M7 | Buat ulang, Lebih singkat, Lebih panjang | Mengirim ulang dengan instruksi tambahan (`variant`: `regenerate`/`shorter`/`longer`) |
| M8 | Rating 👍/👎 | Tersimpan di Postgres (mode, rating, waktu; teks opsional) |
| M9 | Rate limit | Maks 30 request/jam per IP |
| M10 | Mobile-first | Nyaman di layar 360px |

## 🟡 Jika Sempat (Should)

- S1 **Mode Baca Balasan** — input balasan dosen → tafsiran + 2 opsi balasan.
- S2 Slider formalitas (santai / netral / formal).
- S3 Template cepat: "minta bimbingan", "izin tidak hadir", "tanya nilai", "kirim tugas terlambat".
- S4 Peringatan jam kirim berbasis jam lokal pengguna.

## ❌ Di Luar MVP (Won't, untuk sekarang)

- Login/akun, riwayat sinkron
- Ekstensi browser, keyboard Android, bot WhatsApp
- Pembayaran / kuota premium
- Bahasa daerah
- Dashboard analitik internal (cukup query SQL manual)

## Rencana 7 Hari

| Hari | Fokus | Output |
|---|---|---|
| 1 | Riset: wawancara 5 mahasiswa + 1 dosen, kumpulkan 30 contoh pesan | `research/notes.md`, `eval/samples.jsonl` |
| 2 | Tulis aturan etika & prompt per mode, uji manual di playground | `prompts/*.md` |
| 3 | Backend Go: `/api/draft`, `/api/feedback`, rate limit, migrasi DB | API jalan lokal |
| 4 | Frontend Next.js: mode, input, profil, hasil, salin/WA | UI jalan lokal end-to-end |
| 5 | Deploy + uji ke 10 teman | URL publik, rating mulai masuk |
| 6 | Perbaiki prompt berdasarkan 👎 & edit; kerjakan S1 bila sempat | Prompt v2 |
| 7 | Evaluasi (skrip eval dari 30 sampel), video demo 1 menit, pilih lomba | `eval/report.md`, demo |

## Definisi "MVP Sukses"

- 10 orang mencoba, ≥5 memakai lebih dari sekali.
- ≥60% draf disalin tanpa buat ulang.
- Minimal 1 dosen bilang draf Mode Dosen "layak dikirim".
