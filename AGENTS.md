# AGENTS.md — DrafDulu

Panduan untuk AI coding agent (dan manusia) yang bekerja di repo ini. Baca ini sebelum mengubah kode.

## Konteks Produk

DrafDulu menyusun ulang pesan mahasiswa sesuai konteks (Dosen, Mahasiswa, Pengumuman, Perbaiki, Baca Balasan). Detail: `docs/PRD.md`, `docs/MVP_SCOPE.md`, `docs/ARCHITECTURE.md`. **Jangan menambah fitur di luar MVP_SCOPE tanpa diminta.**

## Stack

- Frontend: Next.js (App Router) + TypeScript + Tailwind (`web/`). **Bukan Vite.** Next hanya UI; tidak ada logika bisnis/LLM di route handler Next.
- Backend: Go 1.22+, `gin``, `pgx` (`backend/`)
- DB: Postgres 15+
- LLM: dipanggil hanya dari backend lewat interface `llm.Drafter`

## Perintah

```bash
# backend
cd backend && make run          # go run ./cmd/api, jalan di :8080
cd backend && make test         # wajib lulus sebelum selesai
cd backend && make lint check-tidy

# frontend
cd web && npm install && npm run dev    # jalan di :3000
cd web && npm run lint && npm run typecheck && npm test && npm run build

# evaluasi prompt
cd eval && go run run_eval.go           # tulis hasil ke eval/report.md
```

Env lokal (`backend/.env`, jangan di-commit):
```
LLM_API_KEY=...                          # atau GEMINI_API_KEY
LLM_BASE_URL=https://generativelanguage.googleapis.com/v1beta/openai
LLM_MODEL=gemini-3.5-flash-lite
DATABASE_URL=postgres://postgres:postgres@localhost:5432/drafdulu?sslmode=disable
ALLOWED_ORIGIN=http://localhost:3000
```

Env frontend (`web/.env.local`): `API_ORIGIN=http://localhost:8080` (dipakai rewrites, bukan `NEXT_PUBLIC_*`).

## Arsitektur & Kerapian (WAJIB)

Ikuti `docs/CLEAN_ARCHITECTURE.md`. Ringkasnya:
- Backend **per fitur**: `internal/<fitur>/` berisi `model.go`, `dto.go`, `repository.go`, `service.go`, `handler.go`, `routes.go`. Alur: routes → handler → service → repository.
- Util lintas fitur tanpa logika bisnis di `pkg/` (llm, database, middleware, response). Entry point `cmd/api/main.go`.
- Test Go di subfolder `test/` dalam folder fitur/paket (`internal/draft/service.go` → `internal/draft/test/service_test.go`) dengan paket `<fitur>_test`; fake di satu `test/mock_test.go` per fitur. Test frontend di `features/<fitur>/__tests__/`.
- **Dilarang** membuat file test/scratch asal (`test1.go`, `coba.go`, `debug.go`, folder `tests/`/`testing/`) atau file di root. Eksperimen hanya di `.scratch/` dan hapus sebelum selesai.
- Jalankan checklist §7 di CLEAN_ARCHITECTURE.md sebelum menyatakan selesai.

> Catatan: struktur folder di `ARCHITECTURE.md` §2 versi awal; jika berbeda, **CLEAN_ARCHITECTURE.md yang berlaku**.

## Git & Branching

- **Satu branch per fase** (`fase/0-mvp`, `fase/1-validasi`, ...), dibuat dari `main`. Tidak ada branch per fitur.
- Kerjakan task hanya di branch fase aktif yang tercantum di `docs/TASKS.md`. Jangan commit langsung ke `main`.
- Commit kecil per task, Conventional Commits dengan scope fitur: `feat(draft): ...`, `test(feedback): ...`; tulis `Task: T3.3` di badan commit.
- Centang task di `TASKS.md` dalam commit yang sama saat task selesai.
- Darurat produksi: `hotfix/<deskripsi>` dari `main`.

## Aturan Kode

- **Go:** satu folder per fitur di `internal/`, error dibungkus dengan konteks (`fmt.Errorf("draft: %w", err)`), `context.Context` di semua I/O, tidak ada global state kecuali config.
- **Aturan etika** (`internal/draft/rules.go`) harus deterministik dan punya unit test tabel untuk setiap aturan baru.
- **Prompt** disimpan di `backend/prompts/<mode>.md` dan di-embed. Setiap perubahan prompt → jalankan eval dan sertakan ringkasan skor di PR.
- **TypeScript:** `strict: true`, tanpa `any`. Default Server Component; tambahkan `"use client"` hanya di komponen interaktif. Teks UI dalam Bahasa Indonesia santai-sopan.
- **Mobile-first:** cek tampilan di lebar 360px.

## Privasi (wajib)

- Jangan log atau simpan teks input/output pengguna kecuali lewat jalur `feedback` dengan persetujuan eksplisit.
- API key tidak boleh muncul di frontend, log, atau commit.
- Profil pengguna hanya di `localStorage` browser.

## Perilaku Output LLM

- Jangan mengarang fakta (tanggal, nilai, nama matkul) — gunakan placeholder `[tanggal]`.
- Tolak permintaan menipu (alasan palsu, pemalsuan dokumen) dengan pesan sopan.
- Ikuti bahasa input: Indonesia → Indonesia (baku untuk Mode Dosen, santai-sopan untuk Mode Mahasiswa); Inggris → Inggris dengan nada setara. Teks UI dan tips tetap Bahasa Indonesia.

## Definition of Done

1. `go test ./...`, `go vet`, `npm run lint`, `npm run typecheck`, `npm run build` lulus.
2. Fitur sesuai kriteria di `MVP_SCOPE.md`.
3. Bila prompt berubah: eval dijalankan, tidak ada regresi skor.
4. Tidak ada secret atau teks pengguna di log/commit.
5. Commit kecil dengan pesan jelas (`feat(api): ...`, `fix(web): ...`).

## Yang Jangan Dilakukan

- Menambah login, pembayaran, atau integrasi WhatsApp otomatis.
- Mengganti stack tanpa diskusi.
- Memanggil LLM langsung dari browser.
