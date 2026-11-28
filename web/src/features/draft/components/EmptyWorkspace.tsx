import type { Mode } from "../types.ts";

// Contoh khusus pelajar & mahasiswa (Phase 2). Use case korporat: di luar scope.
const SUGGESTIONS: { title: string; sub: string; text: string; mode: Mode }[] = [
  { title: "Minta bimbingan skripsi", sub: "ke dosen pembimbing", text: "pak mau bimbingan bab 3 kapan bisa", mode: "dosen" },
  { title: "Bagi tugas presentasi", sub: "ke teman kelompok", text: "guys bagi tugas ppt kelompok ya aku slide 1-5 sisanya atur aja deadline jumat", mode: "mahasiswa" },
  { title: "Umumkan ke kelas", sub: "kuis, jadwal, tugas", text: "kuis basis data pindah ke kamis jam 10 di lab 2 bawa laptop", mode: "pengumuman" },
  { title: "Rapikan pertanyaan diskusi", sub: "tempel teks, aku perbaiki", text: "pak mau nanya materi minggu lalu bedanya 2NF sama 3NF apa ya", mode: "perbaiki" },
];

export function EmptyWorkspace({ onPick }: { onPick: (text: string, mode: Mode) => void }) {
  return (
    <div className="hero enter">
      <h1>Mau nge-draf pesan apa hari ini?</h1>
      <p>Untuk dosen, guru, teman sekelas, atau grup kelas.</p>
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
