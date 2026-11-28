"use client";

import { useState } from "react";
import { ArrowRight } from "lucide-react";

const EXAMPLES = {
  dosen: {
    label: "Dosen",
    in: "pak mau bimbingan bab 3 kapan bisa",
    out: "Selamat pagi, Pak [nama dosen].\nMohon maaf mengganggu waktunya. Saya [nama], NIM [NIM], mahasiswa bimbingan Bapak.\nSaya bermaksud mengajukan bimbingan Bab 3 skripsi. Apakah Bapak berkenan meluangkan waktu minggu ini? Saya menyesuaikan jadwal Bapak.\nTerima kasih, Pak.",
    tip: "Kirim di jam kerja (08.00–17.00).",
  },
  mahasiswa: {
    label: "Mahasiswa",
    in: "guys makalah kita bagi aja ya aku bab 1 sisanya terserah deadline jumat",
    out: "Halo semua! Biar makalah kelar sebelum deadline Jumat, aku usul pembagiannya begini:\n• Bab 1: aku\n• Bab 2: [nama]\n• Bab 3: [nama]\n• Penutup & daftar pustaka: [nama]\nKalau ada yang mau tukar, kabari sebelum Rabu malam ya.",
    tip: "Tanggal dan nama yang belum ada ditandai [placeholder].",
  },
  pengumuman: {
    label: "Pengumuman",
    in: "kuis pbo pindah ke kamis jam 10 di lab 2 bawa laptop",
    out: "*PENGUMUMAN KUIS PBO*\nKuis dipindah ke:\n📅 Kamis, [tanggal]\n🕙 10.00 WIB\n📍 Lab 2\nWajib membawa laptop.\nMohon diteruskan ke teman yang belum tahu. Terima kasih!",
    tip: "Format tebal dan baris pendek agar mudah dibaca di grup.",
  },
  perbaiki: {
    label: "Perbaiki",
    in: "maaf pak sy telat ngumpulin tugas soalnya kemarin laptop sy rusak, apa msh bs dikumpulin",
    out: "Selamat siang, Pak [nama dosen]. Mohon maaf, saya [nama] ([NIM]) terlambat mengumpulkan tugas karena laptop saya rusak kemarin.\nApakah saya masih diperkenankan mengumpulkan tugas tersebut? Terima kasih atas pengertiannya, Pak.",
    tip: "Alasan tetap milikmu: DrafDulu hanya merapikan, tidak mengarang.",
  },
};
type Key = keyof typeof EXAMPLES;

export function ChatExamples() {
  const [k, setK] = useState<Key>("dosen");
  const e = EXAMPLES[k];
  return (
    <>
      <div className="tabs reveal" role="tablist" aria-label="Contoh per mode">
        {(Object.keys(EXAMPLES) as Key[]).map((key) => (
          <button
            key={key}
            type="button"
            role="tab"
            id={`tab-${key}`}
            aria-selected={key === k}
            aria-controls="example"
            onClick={() => setK(key)}
          >
            {EXAMPLES[key].label}
          </button>
        ))}
      </div>
      <div className="compare reveal" id="example" role="tabpanel" aria-labelledby={`tab-${k}`}>
        <div className="cmp-col">
          <span className="cmp-label">Yang kamu ketik</span>
          <div className="chat-raw swap" key={`in-${k}`}>
            {e.in}
          </div>
        </div>
        <ArrowRight className="cmp-arrow" size={28} aria-hidden />
        <div className="cmp-col">
          <span className="cmp-label">Draf DrafDulu</span>
          <div className="chat-out swap" key={`out-${k}`}>
            {e.out}
          </div>
          <div className="tip-mini swap" key={`tip-${k}`}>
            {e.tip}
          </div>
        </div>
      </div>
    </>
  );
}
