"use client";

import { useEffect, useState } from "react";

const PREVIEW =
  "Selamat pagi, Pak [nama dosen].\nMohon maaf mengganggu waktunya. Saya [nama], NIM [NIM], mahasiswa bimbingan Bapak.\nIzin mengajukan bimbingan Bab 3 skripsi saya. Kapan Bapak berkenan minggu ini?\nTerima kasih, Pak.";

/** Kartu contoh di hero; draf "diketik" huruf per huruf (langsung utuh bila reduced-motion). */
export function ProductPreview() {
  const [n, setN] = useState(0);

  useEffect(() => {
    if (matchMedia("(prefers-reduced-motion: reduce)").matches) {
      setN(PREVIEW.length); // eslint-disable-line react-hooks/set-state-in-effect -- sinkron dengan preferensi OS
      return;
    }
    const id = setInterval(() => setN((i) => (i >= PREVIEW.length ? (clearInterval(id), i) : i + 1)), 22);
    return () => clearInterval(id);
  }, []);

  return (
    <div className="preview" aria-label="Contoh DrafDulu mengubah pesan ke dosen">
      <div className="pv-bar">
        <span className="pv-dot" />
        <span className="pv-dot" />
        <span className="pv-dot" />
        <span style={{ marginLeft: 8 }}>Mode Dosen</span>
      </div>
      <div className="pv-body">
        <div className="pv-bubble">pak mau bimbingan bab 3 kapan bisa</div>
        <span className="pv-meta">
          <b>v1</b> · Mode Dosen · formal
        </span>
        <p className="sr-only">{PREVIEW}</p>
        <div className={`pv-draft${n < PREVIEW.length ? " typing" : ""}`} aria-hidden>
          {PREVIEW.slice(0, n)}
        </div>
        <div className="tip-mini">Kirim di jam kerja (08.00–17.00) dan sertakan NIM.</div>
        <div className="pv-actions" aria-hidden>
          <span>Lebih singkat</span>
          <span>Lebih panjang</span>
          <span>Salin</span>
        </div>
      </div>
    </div>
  );
}
