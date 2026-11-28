"use client";

import { usePathname } from "next/navigation";
import { Check } from "lucide-react";

const COPY = {
  login: {
    title: "Selamat datang kembali.",
    desc: "Profil, NIM, dan riwayat drafmu tersimpan di semua perangkat.",
    points: ["Riwayat draf tersinkron", "Preferensi gaya tulisan tersimpan", "Template chat favorit selalu siap"],
    note: "Tulis seadanya. DrafDulu, baru kirim.",
  },
  register: {
    title: "Mulai menulis lebih rapi.",
    desc: "Satu akun untuk semua drafmu: ke dosen, teman, dan kelas.",
    points: ["Gratis untuk pelajar & mahasiswa", "Nama & NIM terisi otomatis", "Akses awal fitur draf akademik"],
    note: "Kamu bisa menghapus akun dan seluruh draf kapan saja.",
  },
};

/** Teks panel samping. `key` = halaman → teks lama keluar, teks baru masuk dengan animasi. */
export function AuthSideCopy() {
  const page = usePathname().startsWith("/register") ? "register" : "login";
  const c = COPY[page];
  return (
    <>
      <div className="side-copy" key={page}>
        <h2>{c.title}</h2>
        <p style={{ marginTop: 12 }}>{c.desc}</p>
        <div className="auth-points">
          {c.points.map((p) => (
            <div key={p}>
              <Check size={18} aria-hidden style={{ flexShrink: 0, marginTop: 2 }} />
              {p}
            </div>
          ))}
        </div>
      </div>
      <small className="side-copy" key={`${page}-note`}>
        {c.note}
      </small>
    </>
  );
}
