# Arsitektur — DrafDulu (MVP)

## 1. Gambaran Umum

```
┌──────────────────────┐      HTTPS/JSON      ┌───────────────────────┐      HTTPS      ┌──────────────┐
│  Web App (Next.js)   │ ───────────────────▶ │   API Server (Go)     │ ──────────────▶ │  LLM Provider│
│  App Router, TS, TW  │ ◀─────────────────── │   net/http + gin      │ ◀────────────── │  (API)       │
│  localStorage profil │                      │   prompt builder      │                 └──────────────┘
└──────────────────────┘                      │   rate limiter        │
                                              │   etika rules engine  │
                                              └──────────┬────────────┘
                                                         │ pgx
                                                  ┌──────▼──────┐
                                                  │  Postgres   │
                                                  │  feedback,  │
                                                  │  usage logs │
                                                  └─────────────┘
```

Keputusan kunci:
- **Monorepo** sederhana: `web/` (frontend) dan `backend/` (Go, struktur per fitur).
- **LLM dipanggil hanya dari backend Go** — API key tidak pernah sampai ke browser. Next.js **tidak** memanggil LLM; route handler Next tidak dipakai untuk logika bisnis.
- **Next.js rewrites** meneruskan `/api/*` ke server Go (`next.config.ts`), jadi browser cukup memanggil origin yang sama (CORS lebih sederhana).
- **Aturan etika deterministik di Go** (cek jam, cek identitas, cek "P") + **LLM untuk penulisan ulang**. Aturan bisa diuji unit, tidak bergantung model.
- **Provider LLM diabstraksikan** lewat interface `Drafter` agar mudah ganti model/penyedia.

## 2. Struktur Repo

```
drafdulu/
├── AGENTS.md
├── docs/ (PRD.md, MVP_SCOPE.md, ARCHITECTURE.md)
├── backend/               # detail & aturan: CLEAN_ARCHITECTURE.md §2
│   ├── cmd/api/main.go
│   ├── config/config.go
│   ├── internal/
│   │   ├── draft/         # dto, handler, model, repository, routes, service, rules (+ /test)
│   │   └── feedback/      # dto, handler, model, repository, routes, service (+ /test)
│   ├── pkg/               # llm, database, middleware, response
│   ├── prompts/
│   ├── migrations/
│   ├── seeds/
│   └── Makefile
├── web/                   # Next.js (App Router) — detail di CLEAN_ARCHITECTURE.md §3
│   ├── src/app/           # layout.tsx, page.tsx
│   ├── src/features/draft/
│   ├── src/shared/
│   └── next.config.ts     # rewrites /api/* → server Go
└── eval/
    ├── samples.jsonl      # 30 contoh input + ekspektasi
    └── run_eval.go        # (atau .py) skor otomatis
```

## 3. Kontrak API

### `POST /api/draft`
```json
// request
{
  "mode": "dosen | mahasiswa | pengumuman | perbaiki | baca_balasan",
  "input": "pak mau bimbingan bab 3 kapan bisa",
  "formality": "netral",
  "profile": { "nama": "Rani", "nim": "2201234", "kelas": "TI-3A", "dosen": "Dr. Budi" },
  "client_time": "2026-11-28T22:15:00+07:00",
  "variant": "default | shorter | regenerate"
}
// response 200
{
  "draft_id": "uuid",
  "draft": "Selamat malam, Pak Dr. Budi. Mohon maaf mengganggu waktunya...",
  "tips": [
    { "code": "LATE_HOUR", "message": "Sudah lewat jam 21.00 — pertimbangkan kirim besok pagi." }
  ],
  "changes": []   // diisi untuk mode perbaiki
}
```
Error: `400` input tidak valid, `429` rate limit, `502` LLM gagal (pesan ramah).

### `POST /api/feedback`
```json
{ "draft_id": "uuid", "rating": 1, "copied": true, "share_text": false }
```

### `GET /healthz` → `200 ok`

## 4. Alur `/api/draft`

1. Validasi (mode valid, input 1–1000 karakter).
2. Rate limit per IP (token bucket in-memory; cukup untuk 1 instance).
3. `draft.CekEtika(input, profile, clientTime, mode)` (di `internal/draft/rules.go`) → daftar tips + "fakta yang hilang".
4. `draft.BuildPrompt(mode, formality, profile, missingFacts, variant)` — system prompt dari `prompts/<mode>.md` + few-shot.
5. `llm.Draft(ctx, prompt)` dengan timeout 15 dtk, 1x retry.
6. Post-process: trim, pastikan tidak ada placeholder `[NAMA]` bila profil tersedia; bila tidak ada, biarkan placeholder jelas.
7. Simpan log penggunaan (tanpa teks), kembalikan respons.

## 5. Data Model (Postgres)

```sql
CREATE TABLE drafts (
  id          UUID PRIMARY KEY,
  mode        TEXT NOT NULL,
  formality   TEXT NOT NULL,
  input_len   INT  NOT NULL,
  latency_ms  INT  NOT NULL,
  model       TEXT NOT NULL,
  created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE feedback (
  id          BIGSERIAL PRIMARY KEY,
  draft_id    UUID REFERENCES drafts(id),
  rating      SMALLINT NOT NULL CHECK (rating IN (-1, 1)),
  copied      BOOLEAN NOT NULL DEFAULT false,
  input_text  TEXT,      -- hanya jika pengguna centang "bagikan teks untuk perbaikan"
  output_text TEXT,
  created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);
```
Default: **teks tidak disimpan**. Hanya metadata.

## 6. Prompting

- Satu file system prompt per mode, berisi: peran, aturan etika, format output, larangan (tidak mengarang fakta, tidak membuat alasan palsu), 2–3 contoh few-shot dari riset.
- Output diminta dalam JSON (`{"draft": "...", "changes": [...]}`) lalu divalidasi; fallback ke teks mentah bila parse gagal.
- Fakta yang tidak diketahui (tanggal, nama mata kuliah) → placeholder eksplisit `[tanggal]`, bukan dikarang.

## 7. Evaluasi

- `eval/samples.jsonl`: `{ "mode", "input", "must_include": [...], "must_not_include": [...] }`.
- Skrip menjalankan semua sampel, cek aturan deterministik (ada salam? ada NIM? panjang wajar?) + opsional LLM-as-judge untuk nada.
- Dijalankan tiap kali prompt berubah; hasil ke `eval/report.md`.

## 8. Deploy (murah)

| Komponen | Opsi |
|---|---|
| Frontend (Next.js) | Vercel (paling mulus untuk Next) / Netlify / Cloudflare |
| API Go | Fly.io / Railway / Render (1 instance kecil) |
| Postgres | Neon / Supabase (free tier) |
| Secrets | `LLM_API_KEY`, `DATABASE_URL`, `ALLOWED_ORIGIN` via env |

> Ketersediaan & batas free tier tiap layanan belum dicek — pastikan sebelum memilih.

## 9. Keamanan & Privasi

- CORS hanya untuk domain frontend.
- Batas ukuran body 8 KB.
- Jangan log isi `input` di stdout produksi.
- System prompt menolak permintaan menipu (alasan sakit palsu, pemalsuan tanda tangan, dll.).

## 10. Evolusi Setelah MVP

- Ekstensi WhatsApp Web (content script memanggil API yang sama).
- Keyboard Android (Kotlin) → endpoint sama.
- Streaming respons (SSE) untuk terasa lebih cepat.
- Redis untuk rate limit bila >1 instance.

## 11. Kesiapan Phase 3 (belum dibangun)

Hanya rancangan. **Jangan diimplementasikan sebelum MVP lulus gerbang** (AGENTS.md melarang login di MVP).
Titik integrasi di kode ditandai komentar `PHASE3:` (`grep -rn PHASE3 web/src docs/design`).

| Area | Frontend (Next) | Backend (Go, `internal/<fitur>/`) | Data |
|---|---|---|---|
| Auth & keamanan | Rute `/masuk`, `/daftar`; `src/proxy.ts` (pengganti `middleware` di Next 16) melindungi `/akun`, `/riwayat`, `/dasbor` | `auth`: register/login/logout, sesi via cookie `HttpOnly; Secure; SameSite=Lax`, hash Argon2id | `users`, `sessions` |
| Personalisasi akun | `/akun`: profil pelajar/mahasiswa (nama, NIM/NIS, kampus/sekolah, dosen/wali) + preferensi gaya tulisan. `shared/lib/profile.ts` baca `GET /api/me`, fallback localStorage | `account`: `GET/PUT /api/me` | `profiles`, `writing_prefs` |
| Riwayat tersinkron | Sidebar memuat thread dari server; `useDraft` simpan tiap versi | `history`: `GET/POST /api/history`, `GET /api/history/:id` — teks disimpan **hanya** dengan persetujuan eksplisit | `threads`, `thread_versions` |
| Analitik | `/dasbor`: draf selesai (ditandai Final), mode/topik matkul aktif, progres per minggu | `analytics`: `GET /api/stats` — agregat dari metadata `drafts` + `feedback`, bukan isi teks | view/materialized view |

Urutan yang disarankan: auth → akun → riwayat → analitik. Rate limit pindah dari per-IP ke per-akun setelah auth ada.
