"use client";

import { X } from "lucide-react";
import { wordCount, wordDiff, type Part } from "../diff.ts";

const Parts = ({ parts }: { parts: Part[] }) =>
  parts.map((p, i) => (p.kind === "same" ? p.text : <span key={i} className={p.kind}>{p.text}</span>));

export function CompareCanvas({
  first,
  last,
  lastVersion,
  final,
  onFinal,
  onClose,
  onCopy,
}: {
  first: string;
  last: string;
  lastVersion: number;
  final: boolean;
  onFinal: () => void;
  onClose: () => void;
  onCopy: (text: string) => void;
}) {
  const { left, right } = wordDiff(first, last);

  const exportTxt = () => {
    const a = document.createElement("a");
    a.href = URL.createObjectURL(new Blob([last], { type: "text/plain" }));
    a.download = "drafdulu.txt";
    a.click();
    URL.revokeObjectURL(a.href);
  };

  return (
    <aside className="canvas" aria-label="Bandingkan versi">
      <span className="grabber" />
      <div className="canvas-head">
        <strong>Canvas</strong>
        <span style={{ fontSize: 12, color: "var(--text-3)" }}>v1 ↔ v{lastVersion}</span>
        <button type="button" className="icon-btn" style={{ marginLeft: "auto" }} onClick={onClose} aria-label="Tutup canvas">
          <X size={18} aria-hidden />
        </button>
      </div>
      <div className="cmp">
        <div className="cmp-card">
          <small>v1 · {wordCount(first)} kata</small>
          <Parts parts={left} />
        </div>
        <div className="cmp-card v2">
          <small>
            v{lastVersion} · {wordCount(last)} kata
          </small>
          <Parts parts={right} />
        </div>
      </div>
      {final ? (
        <div className="final-box enter">
          <p>v{lastVersion} ditandai Final</p>
          <div className="row">
            <button type="button" className="btn btn-ink" onClick={() => onCopy(last)}>
              Salin
            </button>
            <a className="btn" href={`https://wa.me/?text=${encodeURIComponent(last)}`} target="_blank" rel="noopener">
              Buka di WhatsApp
            </a>
            <button type="button" className="btn" onClick={exportTxt}>
              Export .txt
            </button>
          </div>
        </div>
      ) : (
        <div className="row">
          <button type="button" className="btn btn-teal" onClick={onFinal}>
            Tandai v{lastVersion} sebagai Final
          </button>
        </div>
      )}
    </aside>
  );
}
