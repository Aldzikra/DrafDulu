# TASKS — DrafDulu (Branch per Fase)

Status: `[ ]` belum · `[~]` sedang · `[x]` selesai
Rujukan: `MVP_SCOPE.md` (M1–M10, S1–S4), `CLEAN_ARCHITECTURE.md`, `ROADMAP.md`.

---

## Strategi Branching

```
main ─────────────●─────────────────●─────────────────●──────▶  (selalu bisa deploy)
        \        ▲ v0.1.0   \      ▲ v0.4.0  \       ▲ v0.5.0
         \       │           \     │          \      │
fase/0-mvp ●─●─●─┘            \    │           \     │
                     fase/1-validasi ●─●─●─●─┘     \    │
                                       fase/2-tempat-ngetik ●─●─┘
```

**Aturan**
1. **Satu fase = satu branch**, dibuat dari `main`:
   `fase/0-mvp` · `fase/1-validasi` · `fase/2-tempat-ngetik` · `fase/3-kompetisi-riset` · `fase/4-pertumbuhan`
2. Semua task dalam satu fase dikerjakan di branch fase itu. **Tidak ada** branch per fitur.
3. Fase berikutnya baru dibuat setelah fase sebelumnya di-merge ke `main`.
4. Rilis tengah fase boleh: merge branch fase → `main` + tag (mis. `v0.1.0`), lalu lanjut kerja di branch yang sama.
5. Akhir fase: PR `fase/<n>-<nama> → main`, tag rilis, branch dihapus.
6. Perbaikan darurat di produksi: `hotfix/<deskripsi>` dari `main`, merge ke `main`, lalu merge `main` ke branch fase aktif.
7. Commit kecil per task, **Conventional Commits dengan scope fitur** agar riwayat tetap terbaca per fitur:
   `feat(draft): tambah rules ONLY_PING` · `test(feedback): handler_test` · `chore(pkg): middleware rate limit`
   Sertakan ID task di badan commit: `Task: T3.3`.

**Definition of Done per task (sebelum commit)**
- [ ] Hanya menyentuh folder fitur terkait (+ wiring di `cmd/api/main.go` / `app/page.tsx` bila perlu)
- [ ] `make test lint check-tidy` lulus; frontend `lint typecheck test build` lulus
- [ ] Tidak ada file test/scratch asal (CLEAN_ARCHITECTURE §4)
- [ ] Task dicentang di file ini dalam commit yang sama

**Definition of Done per fase (sebelum merge ke `main`)**
- [ ] Semua task *Must* fase itu `[x]`
- [ ] Gerbang fase di `ROADMAP.md` dicek & hasilnya dicatat
- [ ] Deploy dari branch fase berhasil (preview) sebelum merge

---

# Branch `fase/0-mvp` (29 Nov – 5 Des 2026)

### Hari 0–1 · Persiapan & Riset
- [ ] **T0.1** Amankan domain `drafdulu.id/.com` & handle @drafdulu
- [x] **T0.2** Buat repo, branch `main` (diproteksi) lalu `fase/0-mvp`
- [x] **T0.3** `AGENTS.md` di root; dokumen lain di `docs/`; `.gitignore`
- [ ] **T1.1** `research/interview.md` + wawancara 5 mahasiswa
- [ ] **T1.2** Wawancara 1–2 dosen
- [ ] **T1.3** 30 contoh pesan anonim → `eval/samples.jsonl`
- [ ] **T1.4** Ringkasan temuan & aturan etika kandidat → `research/notes.md`

### Hari 2–3 · Backend
**Scaffold & pkg**
- [x] **T2.1** `go.mod`, `cmd/api/main.go`, `config/config.go`, `Makefile` (run, test, test-int, lint, check-tidy)
- [x] **T2.2** `GET /healthz`
- [x] **T2.3** Migrasi `0001_init` (tabel `drafts`, `feedback`)
- [x] **T2.4** `pkg/database` (pgx pool)
- [x] **T2.5** `pkg/middleware`: CORS, rate limit 30/jam/IP (**M9**), body ≤8 KB, logging tanpa isi teks
- [x] **T2.6** `pkg/response` helper JSON
- [x] **T2.7** `pkg/llm` client + timeout 15 dtk + 1x retry (+ `client_test.go` dengan `httptest`)

**Fitur draft → `internal/draft/`**
- [x] **T3.1** Prompt `backend/prompts/{dosen,mahasiswa,pengumuman,perbaiki}.md`
- [x] **T3.2** `model.go` (`Mode`, `Profile`, `Draft`, `TipCode`)
- [x] **T3.3** `rules.go` + `rules_test.go` — `ONLY_PING`, `LATE_HOUR`, `MISSING_NIM`, `MISSING_NAME`, `NO_GREETING` (**M5**)
- [x] **T3.4** `dto.go` + `dto_test.go` — validasi mode & ≤1.000 karakter (**M1, M2**)
- [ ] **T3.5** `service.go` + `service_test.go` + `mock_test.go` — prompt, LLM, parse JSON, fallback, varian `shorter`/`regenerate` (**M3, M7**)
- [ ] **T3.6** `repository.go` + `repository_test.go` (integration) — metadata saja
- [x] **T3.7** `handler.go` + `routes.go` + `handler_test.go` → `POST /api/draft` (structural issues test diselesaikan setelah MVP fokus ke integrasi)
- [ ] **T3.8** Wiring di `cmd/api/main.go`

**Fitur feedback → `internal/feedback/`**
- [ ] **T3.9** `model.go`, `dto.go` (+ test)
- [ ] **T3.10** `service.go` + `service_test.go` + `mock_test.go`
- [ ] **T3.11** `repository.go` + `repository_test.go` (integration)
- [ ] **T3.12** `handler.go` + `routes.go` + `handler_test.go` → `POST /api/feedback` (**M8**)
- [ ] **T3.13** Wiring di `cmd/api/main.go`

**Eval**
- [ ] **T3.14** `eval/run_eval.go` membaca `samples.jsonl` → `eval/report.md`

### Hari 4 · Frontend (Next.js)
- [ ] **T4.1** Next.js App Router + TS strict + Tailwind + ESLint + Vitest/RTL
- [ ] **T4.2** Rewrites `/api/*` → Go (`API_ORIGIN`)
- [ ] **T4.3** `shared/ui` dasar (Button, Toast) + layout mobile-first (**M10**)
- [ ] **T4.4** `shared/lib/profile.ts` (localStorage) + test
- [ ] **T4.5** `ProfileSheet` + test (**M4**)
- [ ] **T4.6** `features/draft/`: `api.ts`, `types.ts`, `hooks/useDraft.ts` + test
- [ ] **T4.7** `ModeTabs` — mode tersimpan saat refresh (**M1**)
- [ ] **T4.8** `InputBox` + counter (**M2**)
- [ ] **T4.9** `DraftCard`: Salin, Buka di WhatsApp, Buat ulang, Lebih singkat (**M6, M7**)
- [ ] **T4.10** `EtikaTips` (**M5**)
- [ ] **T4.11** `features/feedback/`: tombol 👍/👎 + opsi bagikan teks (**M8**) + test
- [ ] **T4.12** State loading/error ramah; uji 360px

### Hari 5 · Deploy & Rilis `v0.1.0`
- [ ] **T5.1** Postgres (Neon/Supabase) + migrasi
- [ ] **T5.2** Backend Go (Fly/Railway/Render) + env
- [ ] **T5.3** Web di Vercel + `API_ORIGIN`
- [ ] **T5.4** Smoke test end-to-end di HP
- [ ] **T5.5** PR `fase/0-mvp → main`, tag `v0.1.0` (branch tetap dipakai)
- [ ] **T5.6** Bagikan ke 10 teman + form masukan

### Hari 6–7 · Iterasi & Penutupan Fase
- [ ] **T6.1** Analisis 👎 & pola "buat ulang"
- [ ] **T6.2** Prompt v2; jalankan eval, pastikan tidak regresi
- [ ] **T6.3** *(Should · S1)* Mode Baca Balasan: prompt, model/dto, service, handler, UI + test
- [ ] **T6.4** *(Should · S3)* Template cepat: bimbingan, izin, tanya nilai, tugas telat + test
- [ ] **T7.1** `eval/report.md` final + metrik MVP
- [ ] **T7.2** Video demo 1 menit
- [ ] **T7.3** Pilih lomba target; update ROADMAP
- [ ] **T7.4** Retro singkat + cek gerbang Fase 0
- [ ] **T7.5** PR akhir `fase/0-mvp → main`, tag `v0.2.0`, hapus branch

---

# Branch `fase/1-validasi` (6 – 19 Des 2026)
*(dibuat dari `main` setelah `v0.2.0`; task S1/S3 yang belum selesai dipindah ke sini)*
- [ ] **T8.1** Slider formalitas (S2)
- [ ] **T8.2** Peringatan jam kirim berbasis zona waktu (S4)
- [ ] **T8.3** Template tambahan: minta tanda tangan, konfirmasi jadwal
- [ ] **T8.4** Landing page + waitlist (`features/landing/`, `internal/waitlist/`)
- [ ] **T8.5** Laporan metrik mingguan
- [ ] **T8.6** Wawancara lanjutan 3 dosen
- [ ] **T8.7** Rilis `v0.3.0` / `v0.4.0`, cek gerbang Fase 1

# Branch berikutnya
Rincian task `fase/2-tempat-ngetik`, `fase/3-kompetisi-riset`, `fase/4-pertumbuhan` ditulis saat fase sebelumnya ditutup. Lingkupnya ada di `ROADMAP.md`.
