import { MODES, type Mode } from "../types.ts";

export function ModeTabs({ mode, onChange }: { mode: Mode; onChange: (m: Mode) => void }) {
  return (
    <div className="modes" role="group" aria-label="Pilih mode">
      {MODES.map((m) => (
        <button key={m.id} type="button" className="mode" aria-pressed={m.id === mode} onClick={() => onChange(m.id)}>
          {m.label}
        </button>
      ))}
    </div>
  );
}
