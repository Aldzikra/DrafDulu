# Laporan Eval DrafDulu

_Dibuat 2026-11-28 23:17 · 20 sampel · `eval/run_eval.go`_

**Skor total: 88.6%** (70/79 cek) · latensi p50 950ms (target M3 ≤ 5 dtk)

## Per mode

| Mode | Skor | Cek |
|---|---|---|
| dosen | 68.2% | 15/22 |
| mahasiswa | 90.0% | 18/20 |
| pengumuman | 100.0% | 21/21 |
| perbaiki | 100.0% | 16/16 |

## Per sampel

| ID | Mode | Variant | Skor | Latensi | Gagal |
|---|---|---|---|---|---|
| dosen-01 | dosen | default | 0/1 | 770ms | respons_valid (HTTP 502) |
| dosen-02 | dosen | default | 0/1 | 680ms | respons_valid (HTTP 502) |
| dosen-03 | dosen | default | 0/1 | 660ms | respons_valid (HTTP 502) |
| dosen-04 | dosen | default | 0/1 | 670ms | respons_valid (HTTP 502) |
| dosen-05 | dosen | default | 0/1 | 650ms | respons_valid (HTTP 502) |
| dosen-06 | dosen | default | 0/1 | 680ms | respons_valid (HTTP 502) |
| dosen-07 | dosen | shorter | 4/4 | 950ms |  |
| dosen-08 | dosen | longer | 5/6 | 810ms | kata ≥ 45 (dapat 41) |
| dosen-09 | dosen | default | 6/6 | 1.1s |  |
| mhs-01 | mahasiswa | default | 5/6 | 1.13s | ada jumat |
| mhs-02 | mahasiswa | default | 6/6 | 1.02s |  |
| mhs-03 | mahasiswa | default | 4/4 | 650ms |  |
| mhs-04 | mahasiswa | default | 3/4 | 770ms | ada perpus |
| peng-01 | pengumuman | default | 6/6 | 870ms |  |
| peng-02 | pengumuman | default | 5/5 | 950ms |  |
| peng-03 | pengumuman | default | 5/5 | 630ms |  |
| peng-04 | pengumuman | default | 5/5 | 1.04s |  |
| fix-01 | perbaiki | default | 5/5 | 780ms |  |
| fix-02 | perbaiki | default | 6/6 | 990ms |  |
| fix-03 | perbaiki | default | 5/5 | 1.01s |  |

## Draf yang gagal cek

**dosen-08** — input: `pak mau konsul judul skripsi soal sistem rekomendasi`

```
Selamat pagi, Bapak. Saya Rani dengan NIM 2201234. Saya ingin meminta waktu untuk berkonsultasi mengenai judul skripsi saya yang membahas tentang sistem rekomendasi. Apakah Bapak berkenan meluangkan waktu untuk berdiskusi dalam minggu ini? Saya dapat menyesuaikan dengan jadwal Bapak. Terima kasih.
```

**mhs-01** — input: `guys bagi tugas ppt kelompok ya aku slide 1-5 sisanya atur aja deadline jumat`

```
Teman-teman, yuk kita bagi tugas PPT kelompok [mata kuliah]. Aku ambil slide [nomor slide], sisanya silakan diatur sendiri ya. Deadline pengumpulan tugasnya hari [hari/tanggal]. Mohon konfirmasi bagian kalian di grup ini. Terima kasih!
```

**mhs-04** — input: `teman2 besok kerja kelompok di perpus jam 1 siang jangan telat`

```
Teman-teman, besok kita kerja kelompok di [tempat] jam [jam] ya. Jangan pada telat supaya kita bisa selesai lebih cepat. Tolong konfirmasi kehadirannya di sini ya. Makasih!
```

