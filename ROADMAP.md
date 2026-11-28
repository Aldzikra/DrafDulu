# ROADMAP — DrafDulu (Branch per Fase)

> *DrafDulu — biar chatmu nggak salah nada.*
> Mulai: 28 Nov 2026. Tanggal & angka = target awal, direvisi tiap akhir fase.
> Satu branch per fase, dibuat dari `main`. Aturan lengkap: `TASKS.md` bagian "Strategi Branching".

## Ringkasan

| Fase | Periode (target) | Rilis | Branch | Gerbang lanjut |
|---|---|---|---|---|
| **0. MVP** | 29 Nov – 5 Des 2026 | `v0.1.0`, `v0.2.0` | `fase/0-mvp` | ≥5/10 penguji pakai >1x; ≥60% draf disalin langsung |
| **1. Validasi** | 6 – 19 Des 2026 | `v0.3.0`, `v0.4.0` | `fase/1-validasi` | Retensi 7 hari ≥30%; ≥1 dosen merekomendasikan |
| **2. Tempat Ngetik** | Jan 2027 | `v0.5.0` | `fase/2-tempat-ngetik` | ≥30% pemakaian via ekstensi/share |
| **3. Kompetisi & Riset** | Jan – Mar 2027 | `v0.6.0` | `fase/3-kompetisi-riset` | Lolos ≥1 tahap seleksi lomba |
| **4. Pertumbuhan** | Q2 2027 | `v1.0.0` | `fase/4-pertumbuhan` | Ditentukan setelah Fase 3 |

---

## Fase 0 — MVP · branch `fase/0-mvp`

| Pekerjaan | Lingkup | Folder | Rilis |
|---|---|---|---|
| init | Dokumen, riset, sampel eval | `docs/`, `research/`, `eval/` | – |
| scaffold backend | go.mod, main, config, Makefile, migrasi | `backend/` | v0.1.0 |
| pkg shared | database, middleware, response, llm | `backend/pkg/` | v0.1.0 |
| draft | 4 mode, aturan etika, `POST /api/draft` | `internal/draft/`, `prompts/` | v0.1.0 |
| feedback | rating, `POST /api/feedback` | `internal/feedback/` | v0.1.0 |
| eval | skrip evaluasi prompt | `eval/` | v0.1.0 |
| scaffold web | Next.js, Tailwind, rewrites | `web/` | v0.1.0 |
| web profile | profil localStorage | `features/profile/` | v0.1.0 |
| web draft ui | mode, input, hasil, salin/WA, tips | `features/draft/` | v0.1.0 |
| web feedback ui | 👍/👎 | `features/feedback/` | v0.1.0 |
| deploy | DB, API, Vercel | infra | v0.1.0 |
| prompt v2 | perbaikan prompt dari data uji | `prompts/` | v0.2.0 |
| mvp report | laporan eval, demo | `eval/`, `docs/` | v0.2.0 |

## Fase 1 — Validasi · branch `fase/1-validasi`

| Pekerjaan | Lingkup | Folder |
|---|---|---|
| baca balasan | Tafsir balasan dosen + saran balasan | `internal/draft/`, `features/draft/` |
| template | Template situasi (bimbingan, izin, nilai, telat, tanda tangan) | `features/template/` |
| formality slider | 3 level formalitas | `internal/draft/`, `features/draft/` |
| send time warning | Peringatan jam kirim per zona waktu | `internal/draft/rules.go` |
| landing waitlist | Landing page + waitlist | `features/landing/`, `internal/waitlist/` |
| metrics weekly | Query & laporan metrik mingguan | `eval/`, `docs/` |

Rilis: `v0.3.0` (baca-balasan + template), `v0.4.0` (sisanya).

## Fase 2 — Hadir di Tempat Ngetik · branch `fase/2-tempat-ngetik`

| Pekerjaan | Lingkup | Folder |
|---|---|---|
| ext whatsapp web | Ekstensi Chrome: tombol DrafDulu di kolom chat WA Web | `extension/` (repo/folder baru) |
| pwa share target | Bagikan teks dari app lain → DrafDulu | `web/` |
| streaming sse | Respons streaming | `internal/draft/`, `features/draft/` |

> Folder baru `extension/` perlu ditambahkan ke `CLEAN_ARCHITECTURE.md` sebelum fase dimulai.

## Fase 3 — Kompetisi & Riset · branch `fase/3-kompetisi-riset`

| Pekerjaan | Lingkup |
|---|---|
| research consent | Alur persetujuan eksplisit untuk menyumbang teks ke dataset |
| dataset export | Ekspor dataset anonim + skema label dosen |
| competition | Proposal, pitch deck, naskah video |

Lomba target (mis. GEMASTIK, hackathon kampus, lomba startup mahasiswa): **jadwal & syarat belum dicek**, verifikasi di situs resmi.

## Fase 4 — Pertumbuhan (opsional) · branch `fase/4-pertumbuhan`

| Pekerjaan | Lingkup |
|---|---|
| android keyboard | Keyboard Android memakai API yang sama |
| mode email | Email formal: lamaran magang, surat resmi |
| mode bahasa daerah | Jawa/Sunda untuk konteks lokal |
| quota | Freemium (kuota harian) — dievaluasi, belum diputuskan |

---

## Di Luar Roadmap
- Mengirim pesan otomatis atas nama pengguna
- Membaca isi WhatsApp tanpa aksi pengguna
- Membuat alasan atau dokumen palsu

## Titik Keputusan

| Kapan | Pertanyaan | Jika "tidak" |
|---|---|---|
| Setelah `v0.2.0` | Orang memakai lebih dari sekali? | Wawancara ulang; pertimbangkan fokus ke Mode Baca Balasan |
| Setelah `v0.4.0` | Dosen menilai draf lebih baik dari LLM umum? | Perdalam aturan etika & few-shot sebelum Fase 2 |
| Setelah `v0.5.0` | Ekstensi menaikkan pemakaian? | Tunda Fase 4, fokus web + kompetisi |
