# Panduan Arsitektur & Kerapian Repo — DrafDulu

Dokumen ini **wajib diikuti** oleh manusia maupun AI coding agent. Tujuannya: struktur **per fitur** yang konsisten, alur dependensi satu arah, dan **tidak ada file test/scratch berserakan**.

---

## 1. Prinsip Inti

1. **Satu fitur = satu folder** di `internal/`. Semua yang menyangkut fitur itu tinggal di sana.
2. **Setiap folder fitur punya set file yang sama** (lihat §2.2). Jangan menciptakan nama file baru di luar pola.
3. **Alur dependensi satu arah:** `routes → handler → service → repository → database`. Tidak boleh lompat atau berbalik.
4. **Fitur tidak saling meng-import repository/handler fitur lain.** Kalau butuh, panggil **service**-nya lewat interface.
5. Kode yang dipakai lintas fitur dan **tidak punya logika bisnis** → `pkg/`.
6. Jika ragu mau taruh di mana, **jangan buat file baru** — tanya dulu atau taruh di file pola yang sudah ada.

---

## 2. Backend (Go) — Struktur Per Fitur

### 2.1 Struktur folder

```
backend/
├── cmd/
│   └── api/
│       └── main.go              # wiring saja: load config, buka DB, register routes, run server
├── config/
│   └── config.go                # baca env → struct Config
├── internal/
│   ├── draft/                   # fitur: membuat draf pesan
│   │   ├── dto.go
│   │   ├── handler.go
│   │   ├── model.go
│   │   ├── repository.go
│   │   ├── routes.go
│   │   ├── service.go
│   │   ├── rules.go             # aturan etika (khusus fitur draft, lihat §2.3)
│   │   └── test/
│   │       ├── dto_test.go
│   │       ├── handler_test.go
│   │       ├── service_test.go
│   │       ├── rules_test.go
│   │       ├── repository_test.go   # //go:build integration
│   │       └── mock_test.go         # fake Repository & LLM untuk test fitur ini
│   └── feedback/                # fitur: rating 👍/👎
│       ├── dto.go
│       ├── handler.go
│       ├── model.go
│       ├── repository.go
│       ├── routes.go
│       ├── service.go
│       └── test/
│           ├── dto_test.go
│           ├── handler_test.go
│           ├── service_test.go
│           ├── repository_test.go
│           └── mock_test.go
├── pkg/                         # util lintas fitur, TANPA logika bisnis
│   ├── llm/                     # client provider LLM (implementasi interface di service)
│   ├── database/                # koneksi pgx pool
│   ├── middleware/              # CORS, rate limit, logging, recover
│   └── response/                # helper JSON sukses/error yang seragam
├── prompts/                     # system prompt per mode (.md), di-embed
├── migrations/                  # 0001_init.up.sql / .down.sql
├── seeds/                       # data awal (opsional)
├── .env                         # TIDAK di-commit
├── .gitignore
├── go.mod / go.sum
└── Makefile
```

### 2.2 Tanggung jawab tiap file dalam folder fitur

| File | Isi | Boleh memanggil | DILARANG |
|---|---|---|---|
| `model.go` | Struct entitas & konstanta domain (`Draft`, `Mode`, `Tip`) | stdlib | import `net/http`, `pgx`, fitur lain |
| `dto.go` | Struct request/response JSON + `Validate()` + konversi DTO↔model | `model.go` | query DB, logika bisnis |
| `repository.go` | `type Repository interface` + implementasi Postgres (`pgRepository`) | `pkg/database`, `model.go` | logika bisnis, HTTP |
| `service.go` | `type Service interface` + implementasi; **semua logika bisnis** | `Repository`, interface eksternal (mis. `LLMClient`), `model.go` | `net/http`, `*gin.Context`/`http.Request`, SQL langsung |
| `handler.go` | Parse request → panggil service → tulis response | `Service`, `dto.go`, `pkg/response` | SQL, panggilan LLM, logika bisnis |
| `routes.go` | `func RegisterRoutes(r chi.Router, h *Handler)` | `handler.go`, `pkg/middleware` | apa pun selain daftar route |
| `rules.go` *(opsional)* | Fungsi murni aturan domain yang rumit | `model.go`, stdlib | I/O apa pun |

> File tambahan selain tabel di atas **hanya boleh** jika disetujui dan dicatat di sini. Saat ini satu-satunya: `internal/draft/rules.go`.
>
> File test **tidak** ditaruh langsung di folder fitur; letaknya di `<fitur>/test/` (lihat §4).

### 2.3 Contoh singkat

```go
// internal/draft/service.go
type LLMClient interface {
    Generate(ctx context.Context, prompt string) (string, error)
}

type Service interface {
    Create(ctx context.Context, in CreateDraftInput) (Draft, error)
}

type service struct {
    repo  Repository
    llm   LLMClient
    clock func() time.Time
}

func NewService(repo Repository, llm LLMClient, clock func() time.Time) Service {
    return &service{repo: repo, llm: llm, clock: clock}
}
```

```go
// cmd/api/main.go (wiring)
llmClient := llm.NewClient(cfg.LLMAPIKey)
draftRepo := draft.NewRepository(db)
draftSvc  := draft.NewService(draftRepo, llmClient, time.Now)
draft.RegisterRoutes(r, draft.NewHandler(draftSvc))
```

Interface (`Repository`, `LLMClient`) didefinisikan **di fitur yang memakainya**, bukan di `pkg/`. `pkg/llm` cukup memenuhi interface itu.

### 2.4 Menambah fitur baru

1. Buat folder `internal/<fitur>/` (nama tunggal, huruf kecil: `draft`, bukan `drafts`/`Draft`).
2. Buat **keenam** file pola: `model.go`, `dto.go`, `repository.go`, `service.go`, `handler.go`, `routes.go`.
3. Buat subfolder `test/` berisi test (minimal `service_test.go`) dengan paket `<fitur>_test`.
4. Daftarkan di `cmd/api/main.go`.
5. Migrasi tabel baru di `migrations/`.

---

## 3. Frontend (Next.js App Router + TS)

```
web/
├── next.config.ts          # rewrites /api/* → server Go
└── src/
    ├── app/                # HANYA file konvensi Next: layout.tsx, page.tsx, loading.tsx, error.tsx
    ├── features/
    │   └── draft/
    │       ├── components/ # ModeTabs.tsx, InputBox.tsx, DraftCard.tsx, EtikaTips.tsx
    │       ├── hooks/      # useDraft.ts
    │       ├── api.ts      # pemanggilan /api/draft
    │       ├── types.ts
    │       └── __tests__/  # SEMUA test fitur draft di sini
    └── shared/
        ├── ui/             # Button, Toast (generik)
        ├── lib/            # profile.ts (localStorage), format.ts
        └── __tests__/
```

Aturan:
- `app/` tidak berisi komponen, util, atau test. `page.tsx` tipis: merakit komponen dari `features/`.
- **Tidak ada** `app/api/**/route.ts` untuk logika bisnis — semua lewat server Go via rewrites.
- Default Server Component; `"use client"` hanya di komponen interaktif.
- Komponen tidak memanggil `fetch` langsung → lewat `features/<x>/api.ts` atau hook.
- `shared/` tidak boleh import dari `features/`.
- `localStorage` hanya di client component / hook client.

---

## 4. Aturan File Test (PENTING)

### 4.1 Lokasi & nama yang diizinkan

| Jenis | Lokasi | Nama |
|---|---|---|
| Unit test Go | `<fitur>/test/` (paket `<fitur>_test`) | `service_test.go`, `handler_test.go`, `rules_test.go`, `dto_test.go` |
| Integration test Go (DB) | `<fitur>/test/` | `repository_test.go` + `//go:build integration` di baris pertama |
| Fake/mock Go | `<fitur>/test/` | **satu** file `mock_test.go` per fitur |
| Test `pkg/` | `pkg/<paket>/test/` (paket `<paket>_test`) | `<nama_file>_test.go` |
| Fixture | `<fitur>/testdata/` | deskriptif: `dosen_basic.json` |
| Test frontend | `features/<fitur>/__tests__/` atau `shared/__tests__/` | `DraftCard.test.tsx`, `useDraft.test.ts` |
| Evaluasi prompt | `eval/` | `samples.jsonl`, `run_eval.go`, `report.md` |

Nama `_test.go` **harus** cocok dengan file sumber: hanya `model_test.go`, `dto_test.go`, `repository_test.go`, `service_test.go`, `handler_test.go`, `routes_test.go`, `rules_test.go`, dan `mock_test.go`. Karena test berada di direktori terpisah, deklarasikan `package <fitur>_test` dan akses API paket lewat import (hanya identifier yang diekspor).

### 4.2 DILARANG

- ❌ File test di root `backend/`, `cmd/`, `config/`, atau root repo.
- ❌ Nama asal: `test.go`, `test1.go`, `new_test.go`, `temp_test.go`, `draft_test_v2.go`, `debug.go`, `coba.go`, `scratch.*`, `playground.*`, `foo.test.ts`.
- ❌ Folder `tests/` atau `testing/`; test hanya boleh di `<fitur>/test/` atau `pkg/<paket>/test/`.
- ❌ `main()` tambahan di luar `cmd/api/`.
- ❌ Mock tersebar di banyak file atau diduplikasi antar fitur.
- ❌ Unit test yang memanggil LLM asli, internet, atau DB. Pakai fake dari `mock_test.go`.
- ❌ `t.Skip()` tanpa alasan.

### 4.3 Eksperimen sementara

Hanya di **`.scratch/`** (di-gitignore). Hapus sebelum selesai. Jangan pernah commit.

### 4.4 Gaya test Go

- **Table-driven** untuk `rules.go`, validasi DTO, dan cabang service.
- Nama subtest deskriptif: `t.Run("tanpa NIM memunculkan tip MISSING_NIM", ...)`.
- Gunakan `t.Helper()` di fungsi bantu; jangan bikin paket `utils`/`helpers`.
- Test handler pakai `httptest` + fake `Service`, bukan service asli.

```go
// internal/draft/test/rules_test.go
package draft_test

func TestCekEtika(t *testing.T) {
    tests := []struct {
        name string
        in   string
        jam  int
        want []draft.TipCode
    }{
        {"pesan cuma P", "P", 10, []draft.TipCode{draft.TipOnlyPing}},
        {"lewat jam 21", "Selamat malam pak...", 22, []draft.TipCode{draft.TipLateHour}},
    }
    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            got := draft.CekEtika(tt.in, draft.Profile{}, jamKe(tt.jam))
            assertTips(t, got, tt.want)
        })
    }
}
```

> `jamKe` dan `assertTips` adalah helper lokal di `test/` (paket `draft_test`), bukan paket util terpisah.

---

## 5. Penamaan & Kerapian Umum

- Folder fitur: tunggal, huruf kecil (`draft`, `feedback`).
- Paket `pkg/` huruf kecil satu kata; tidak ada paket `utils`/`helpers`/`common`.
- TS: komponen `PascalCase.tsx`, hook `useCamelCase.ts`, lainnya `camelCase.ts`.
- Migrasi: `NNNN_deskripsi.up.sql` / `.down.sql`, berurutan.
- Tidak ada kode di-comment-out > 3 baris, `fmt.Println`, atau `console.log` debug di commit.

---

## 6. Makefile (perintah standar)

```makefile
run:            ; go run ./cmd/api
test:           ; go test ./...
test-int:       ; go test -tags=integration ./...
lint:           ; go vet ./...
migrate-up:     ; migrate -path migrations -database "$$DATABASE_URL" up
check-tidy:     ; @! find . -name '*.go' | grep -E '/(tests|testing|scratch|tmp)/|/(test[0-9]*|debug|coba|temp)\.go$$|_test_v[0-9]' || (echo "File test/scratch tidak rapi!" && exit 1)
```

> Perintah `migrate` diasumsikan memakai golang-migrate; sesuaikan bila memakai tool lain.

---

## 7. Checklist Sebelum Selesai (untuk Agent)

- [ ] Fitur baru berada di `internal/<fitur>/` dengan 6 file pola.
- [ ] Test berada di `<fitur>/test/` atau `pkg/<paket>/test/` dengan paket `_test`.
- [ ] Tidak ada file di luar pola §2.2 / §4.1.
- [ ] `handler.go` tidak berisi SQL/LLM; `service.go` tidak import `net/http`; `model.go` tidak import paket luar.
- [ ] Fitur tidak meng-import `repository`/`handler` fitur lain.
- [ ] `make test`, `make lint`, `make check-tidy` lulus; frontend `npm run lint && npm run typecheck && npm test && npm run build` lulus.
- [ ] `git status` bersih dari file scratch/test asal; `.scratch/` tidak ter-commit.

---

## 8. `.gitignore` minimal

```gitignore
.env
.scratch/
uploads/
web/node_modules/
web/.next/
web/.env.local
backend/bin/
coverage/
*.out
```
