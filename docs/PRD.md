# PRD — DrafDulu

> *DrafDulu — biar chatmu nggak salah nada.*
> Status: Draf v0.1 · Pemilik: (isi namamu) · Tanggal: 28 Nov 2026

## 1. Ringkasan

DrafDulu adalah asisten komunikasi untuk mahasiswa Indonesia. Pengguna menulis pesan seadanya, memilih mode (Dosen, Mahasiswa, Pengumuman, Perbaiki), lalu DrafDulu menyusunnya ulang dengan nada, struktur, dan etika yang sesuai konteks — siap disalin ke WhatsApp, email, atau LMS.

Pembeda utama dibanding "minta ChatGPT bikinin chat sopan":
1. **Etika lokal tertanam** — aturan tak tertulis chat ke dosen (salam, identitas + NIM, jam kirim, follow-up) dibangun dari riset pengguna, bukan tebakan model.
2. **Mode Baca Balasan** — membantu menafsirkan balasan singkat dosen ("ok", "nanti", "temui saya") dan menyarankan langkah lanjut.
3. **Cepat & spesifik** — satu layar, satu klik salin, tanpa perlu menulis prompt.

## 2. Masalah

- Mahasiswa sering bingung cara menghubungi dosen: takut tidak sopan, takut diabaikan, atau salah waktu.
- Pesan ke teman/grup sering bertele-tele atau ambigu; pengumuman kelas sering tidak terbaca.
- Asisten AI umum butuh prompt panjang dan tidak paham konvensi kampus Indonesia.

> ⚠️ Asumsi — perlu divalidasi lewat wawancara (lihat §9): besarnya keresahan, frekuensi, dan apakah mahasiswa mau pakai alat terpisah.

## 3. Target Pengguna

| Persona | Kebutuhan | Mode utama |
|---|---|---|
| **Mahasiswa tingkat akhir** (bimbingan skripsi) | Minta jadwal bimbingan, kirim revisi, follow-up yang tidak dibalas | Dosen, Baca Balasan |
| **Mahasiswa baru** | Belum paham etika chat dosen | Dosen, Perbaiki |
| **Ketua kelas / pengurus organisasi** | Broadcast info yang ringkas & jelas | Pengumuman |
| **Mahasiswa umum** | Chat ke teman/kelompok yang jelas tanpa kaku | Mahasiswa |

## 4. Tujuan & Non-Tujuan

**Tujuan (MVP)**
- Menghasilkan draf yang bisa langsung dikirim (≤1 edit kecil) untuk ≥70% percobaan.
- Waktu dari input ke draf ≤5 detik (p50).
- 10 pengguna uji aktif dalam minggu pertama.

**Non-tujuan (MVP)**
- Mengirim pesan langsung ke WhatsApp/email atas nama pengguna.
- Akun, riwayat sinkron antar-perangkat, pembayaran.
- Integrasi keyboard Android / ekstensi browser (fase berikutnya).

## 5. Fitur

### 5.1 Mode
1. **Mode Dosen** — sopan & profesional. Memastikan ada: salam pembuka, perkenalan (nama, NIM, kelas/mata kuliah), maksud jelas di awal, permintaan spesifik, penutup & terima kasih. Memberi peringatan bila: dikirim di luar jam wajar, pesan hanya "P"/"Pak", atau tidak ada identitas.
2. **Mode Mahasiswa** — santai, jelas, komunikatif. Ringkas, tidak kaku, poin penting tidak tenggelam.
3. **Mode Pengumuman** — ringkas & mudah dipindai: judul, poin waktu/tempat/tenggat, aksi yang diminta, kontak. Format ramah WhatsApp (*tebal*, emoji secukupnya).
4. **Mode Perbaiki** — merapikan teks pengguna (ejaan, struktur, nada) sambil menjaga maksud asli; menampilkan perubahan utama.
5. **Mode Baca Balasan** *(nice-to-have MVP)* — tempel balasan dosen → interpretasi singkat + 1–2 draf balasan lanjutan.

### 5.2 Kontrol tambahan
- Tingkat formalitas (slider 3 level) per mode.
- Isian opsional: nama, NIM, kelas, nama dosen/gelar — disimpan **lokal** di browser.
- Tombol **Salin**, **Buka di WhatsApp** (`wa.me/?text=`), **Buat ulang**, **Lebih singkat**.
- Catatan etika ("Tips: kirim di jam kerja, 08.00–17.00") — tampil bila relevan.

## 6. Alur Pengguna Utama

1. Buka web → pilih mode (default: Dosen).
2. Tulis maksud seadanya: *"pak mau bimbingan bab 3 kapan bisa"*.
3. (Opsional) isi profil sekali.
4. Klik **DrafDulu** → draf muncul + catatan etika.
5. Salin / buka di WhatsApp. Beri 👍/👎 (untuk evaluasi).

## 7. Metrik

| Metrik | Definisi | Target awal |
|---|---|---|
| Tingkat pakai-langsung | % draf disalin tanpa "buat ulang" | ≥60% |
| Rating | % 👍 dari total rating | ≥75% |
| Retensi uji | pengguna kembali dalam 7 hari | ≥40% dari 10 penguji |
| Latensi | p50 waktu generate | ≤5 dtk |

> Angka target adalah tebakan awal, bukan benchmark — revisi setelah minggu pertama.

## 8. Privasi & Etika

- Tidak ada akun; profil disimpan di `localStorage`.
- Teks pengguna dikirim ke penyedia LLM hanya untuk menghasilkan draf; **tidak disimpan** di server kecuali pengguna mengirim rating (dan itu pun teks disimpan dalam bentuk teranonimkan / opsional, lihat ARCHITECTURE.md).
- Jangan menghasilkan konten menipu (mis. alasan palsu sakit, pemalsuan surat). Tolak dengan sopan.
- Cantumkan disclaimer singkat: draf AI, periksa sebelum kirim.

## 9. Riset yang Harus Dilakukan

- Wawancara 5 mahasiswa: kapan terakhir bingung chat dosen, apa yang ditulis, hasilnya.
- Wawancara 1–2 dosen: apa yang paling mengganggu / paling disukai dari chat mahasiswa.
- Kumpulkan 30 contoh pesan (buruk & baik, anonim) → bahan aturan etika & evaluasi.

## 10. Risiko

| Risiko | Mitigasi |
|---|---|
| "Apa bedanya sama ChatGPT?" | Fokus etika lokal + Baca Balasan + UX satu klik; tunjukkan perbandingan di demo |
| Draf terlalu kaku/"bau AI" | Contoh few-shot dari pesan asli; mode formalitas; uji dengan dosen |
| Biaya API | Model kecil/murah, batas panjang input, rate limit per IP |
| Penyalahgunaan (alasan palsu) | Aturan penolakan di system prompt + filter sederhana |

## 11. Roadmap Singkat

- **Minggu 1:** MVP web (lihat MVP_SCOPE.md), uji ke 10 teman.
- **Minggu 2–3:** Baca Balasan matang, template per situasi (izin, bimbingan, revisi nilai), landing page.
- **Berikutnya:** ekstensi WhatsApp Web, keyboard Android, mode bahasa daerah, dataset kesopanan untuk riset.
