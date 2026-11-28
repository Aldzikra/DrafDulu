-- Seed data pengembangan lokal. JANGAN dijalankan di produksi.
-- Jalankan: make seed   (idempoten: aman diulang, data seed lama diganti)
--
-- Isi: 5 akun `users` (login: <email di bawah> / rahasia123), 60 baris `drafts` (metadata saja, tanpa teks — sesuai AGENTS.md § Privasi) tersebar
-- 14 hari terakhir di 4 mode, dan 30 baris `feedback`. Hanya 2 feedback yang punya teks,
-- keduanya SINTETIS (mensimulasikan pengguna yang mencentang "bagikan teks").
-- UUID deterministik: md5('drafdulu-seed-<n>')::uuid → bisa dihapus/dibuat ulang dengan tepat.

BEGIN;

DELETE FROM feedback WHERE draft_id IN (SELECT md5('drafdulu-seed-' || n)::uuid FROM generate_series(1, 60) n);
DELETE FROM drafts   WHERE id       IN (SELECT md5('drafdulu-seed-' || n)::uuid FROM generate_series(1, 60) n);

INSERT INTO drafts (id, mode, formality, input_len, latency_ms, model, created_at)
SELECT
    md5('drafdulu-seed-' || n)::uuid,
    (ARRAY['dosen', 'dosen', 'dosen', 'mahasiswa', 'pengumuman', 'perbaiki'])[1 + n % 6],  -- Mode Dosen paling sering
    (ARRAY['netral', 'netral', 'formal', 'santai'])[1 + n % 4],
    20 + (n * 37) % 400,                                   -- panjang input 20–419 karakter
    600 + (n * 211) % 3400,                                -- latensi 0,6–4 dtk (target p50 ≤ 5 dtk)
    'gemini-3.5-flash-lite',
    now() - ((n * 5) % 14) * interval '1 day' - ((n * 7) % 24) * interval '1 hour'
FROM generate_series(1, 60) n;

-- Feedback untuk 28 draf: ~80% 👍, ~60% disalin.
INSERT INTO feedback (draft_id, rating, copied, created_at)
SELECT
    md5('drafdulu-seed-' || n)::uuid,
    CASE WHEN n % 10 < 7 THEN 1 ELSE -1 END,
    n % 5 < 3,
    d.created_at + interval '2 minutes'
FROM generate_series(2, 56, 2) n
JOIN drafts d ON d.id = md5('drafdulu-seed-' || n)::uuid;

-- 2 feedback dengan teks (SINTETIS, bukan data pengguna).
INSERT INTO feedback (draft_id, rating, copied, input_text, output_text, created_at)
SELECT md5('drafdulu-seed-' || n)::uuid, r, c, i, o, d.created_at + interval '3 minutes'
FROM (VALUES
    (58, -1, false,
     'guys bagi tugas ppt kelompok ya aku slide 1-5 sisanya atur aja deadline jumat',
     'Teman-teman, mari bagi tugas PPT kelompok. Aku ambil slide [nomor slide], sisanya silakan diatur. Deadline [hari] [tanggal].'),
    (60, 1, true,
     'pak mau bimbingan bab 3 kapan bisa',
     'Selamat pagi, Pak [nama dosen]. Saya [nama], NIM [NIM]. Izin mengajukan bimbingan Bab 3. Kapan Bapak berkenan minggu ini? Terima kasih, Pak.')
) AS v(n, r, c, i, o)
JOIN drafts d ON d.id = md5('drafdulu-seed-' || v.n)::uuid;

-- Akun dev (SINTETIS). Semua kata sandi: rahasia123 (hash bcrypt cost 10).
-- Domain .test (RFC 2606) → tidak mungkin email asli. Diganti ulang tiap make seed.
DELETE FROM users WHERE email LIKE '%@drafdulu.test';

INSERT INTO users (full_name, email, password, jenjang, sekolah, created_at, updated_at)
SELECT v.full_name, v.email, '$2a$10$nNhMkP/kNG2ReplZ9JjjAuvNqujuUPIs3Dfovsr.kYODA5AJfPGg.', v.jenjang, v.sekolah, t, t
FROM (VALUES
    ('Rani Putri',      'rani@drafdulu.test',  'Mahasiswa S1',      'Universitas Contoh',    13),
    ('Budi Santoso',    'budi@drafdulu.test',  'Mahasiswa S1',      'Institut Contoh',       10),
    ('Sari Wulandari',  'sari@drafdulu.test',  'Mahasiswa D3 / D4', 'Politeknik Contoh',      6),
    ('Dimas Pratama',   'dimas@drafdulu.test', 'SMA / SMK / MA',    NULL,                     3),
    ('Ayu Lestari',     'ayu@drafdulu.test',   'Pascasarjana',      'Universitas Contoh',     1)
) AS v(full_name, email, jenjang, sekolah, days_ago)
CROSS JOIN LATERAL (SELECT now() - v.days_ago * interval '1 day' AS t) ts;

COMMIT;
