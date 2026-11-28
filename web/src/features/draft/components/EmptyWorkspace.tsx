import type { Mode } from "../types.ts";

const SUGGESTIONS: { title: string; sub: string; text: string; mode: Mode }[] = [
  { title: "Minta bimbingan", sub: "ke dosen pembimbing skripsi", text: "pak mau bimbingan bab 3 kapan bisa", mode: "dosen" },
  { title: "Izin tidak hadir", sub: "kelas atau praktikum", text: "bu saya izin tidak masuk praktikum besok karena sakit", mode: "dosen" },
  { title: "Umumkan ke kelas", sub: "jadwal, tugas, kuis", text: "kuis PBO pindah ke kamis jam 10 di lab 2", mode: "pengumuman" },
  { title: "Rapikan pesanku", sub: "tempel teks, aku perbaiki", text: "pak tugasnya udah saya kirim ya maaf telat", mode: "perbaiki" },
];

export function EmptyWorkspace({ onPick }: { onPick: (text: string, mode: Mode) => void }) {
  return (
    <div className="hero enter">
      <h1>Mau nge-draf apa hari ini?</h1>
      <div className="suggest">
        {SUGGESTIONS.map((s) => (
          <button key={s.title} type="button" onClick={() => onPick(s.text, s.mode)}>
            <b>{s.title}</b>
            <br />
            <span>{s.sub}</span>
          </button>
        ))}
      </div>
    </div>
  );
}
