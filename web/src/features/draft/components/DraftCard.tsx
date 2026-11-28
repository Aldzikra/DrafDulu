import type { Formality, Mode, Tip, Variant } from "../types.ts";
import { modeLabel } from "../types.ts";

export type ReviseOpts = { variant?: Variant; formality?: Formality };

const CHIPS: { label: string; opts: ReviseOpts }[] = [
  { label: "Lebih singkat", opts: { variant: "shorter" } },
  { label: "Lebih panjang", opts: { variant: "longer" } },
  { label: "Lebih formal", opts: { formality: "formal", variant: "regenerate" } },
  { label: "Buat ulang", opts: { variant: "regenerate" } },
];

export function DraftCard({
  version,
  mode,
  text,
  tips,
  latest,
  busy,
  onRevise,
  onCopy,
}: {
  version: number;
  mode: Mode;
  text: string;
  tips: Tip[];
  latest: boolean;
  busy: boolean;
  onRevise: (label: string, opts: ReviseOpts) => void;
  onCopy: (text: string) => void;
}) {
  return (
    <article className={`draft enter${latest ? " latest" : ""}`}>
      <span className="draft-meta">
        <b>v{version}</b> · Mode {modeLabel(mode)}
      </span>
      <div className="draft-card">{text}</div>
      {tips.length > 0 && (
        <div className="tip" role="note" aria-label="Catatan etika">
          {tips.length === 1 ? tips[0].message : (
            <ul>
              {tips.map((t) => (
                <li key={t.code}>{t.message}</li>
              ))}
            </ul>
          )}
        </div>
      )}
      {latest && (
        <div className="chips">
          {CHIPS.map((c) => (
            <button key={c.label} type="button" className="chip" disabled={busy} onClick={() => onRevise(c.label, c.opts)}>
              {c.label}
            </button>
          ))}
          <button type="button" className="chip" onClick={() => onCopy(text)}>
            Salin
          </button>
        </div>
      )}
    </article>
  );
}
