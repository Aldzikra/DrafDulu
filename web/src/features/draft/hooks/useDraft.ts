"use client";

import { useCallback, useState, useSyncExternalStore } from "react";
import { loadProfile } from "@/shared/lib/profile";
import { createDraft, localRFC3339 } from "../api.ts";
import type { Formality, Mode, Turn, Variant } from "../types.ts";

const MODE_KEY = "drafdulu_mode";
const listeners = new Set<() => void>();
const subscribe = (cb: () => void) => {
  listeners.add(cb);
  return () => listeners.delete(cb);
};
const readMode = () => (localStorage.getItem(MODE_KEY) as Mode | null) ?? "dosen";

/** Mode tersimpan di localStorage supaya tahan refresh (M1). */
export function useMode() {
  const mode = useSyncExternalStore(subscribe, readMode, () => "dosen" as Mode);
  const setMode = useCallback((m: Mode) => {
    localStorage.setItem(MODE_KEY, m);
    listeners.forEach((l) => l());
  }, []);
  return [mode, setMode] as const;
}

// PHASE3: saat ada akun, `turns` disimpan ke riwayat tersinkron (POST /api/history) setelah
// setiap draf berhasil, dan dimuat ulang dari server saat thread lama dibuka dari sidebar.
export function useDraft() {
  const [mode, setMode] = useMode();
  const [turns, setTurns] = useState<Turn[]>([]);
  const [source, setSource] = useState(""); // input asli untuk chip "Lebih singkat" dll.

  const loading = turns.length > 0 && !turns.at(-1)!.result && !turns.at(-1)!.error;

  const run = useCallback(
    async (label: string, input: string, opts: { variant?: Variant; formality?: Formality; mode?: Mode } = {}) => {
      const m = opts.mode ?? mode;
      setTurns((t) => [...t, { label, input, mode: m }]);
      const settle = (patch: Partial<Turn>) =>
        setTurns((t) => t.map((x, i) => (i === t.length - 1 ? { ...x, ...patch } : x)));
      try {
        const result = await createDraft({
          mode: m,
          input,
          variant: opts.variant,
          formality: opts.formality,
          profile: loadProfile(),
          client_time: localRFC3339(),
        });
        settle({ result });
      } catch (e) {
        settle({ error: e instanceof Error ? e.message : "Draf gagal dibuat." });
      }
    },
    [mode],
  );

  /** Pesan baru dari composer atau kartu saran. */
  const submit = useCallback(
    (input: string, m?: Mode) => {
      setSource(input);
      return run(input, input, { mode: m });
    },
    [run],
  );

  /** Revisi dari chip: kirim ulang input asli dengan instruksi tambahan (M7). */
  const revise = useCallback(
    (label: string, opts: { variant?: Variant; formality?: Formality }) => run(label, source, opts),
    [run, source],
  );

  const reset = useCallback(() => {
    setTurns([]);
    setSource("");
  }, []);

  return { mode, setMode, turns, loading, submit, revise, reset };
}
