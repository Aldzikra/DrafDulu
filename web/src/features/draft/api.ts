import type { DraftRequest, DraftResponse } from "./types.ts";

/** Waktu lokal RFC3339 dengan offset (mis. 2026-11-28T21:05:00+07:00) agar aturan LATE_HOUR pakai jam pengguna. */
export function localRFC3339(d = new Date()): string {
  const off = -d.getTimezoneOffset();
  const pad = (n: number) => String(Math.floor(Math.abs(n))).padStart(2, "0");
  const local = new Date(d.getTime() + off * 60_000).toISOString().slice(0, 19);
  return `${local}${off >= 0 ? "+" : "-"}${pad(off / 60)}:${pad(off % 60)}`;
}

// PHASE3: request ikut cookie sesi (same-origin via rewrites) → backend tahu user_id untuk
// riwayat & analitik. 401 → arahkan ke /masuk. Tidak ada token di localStorage.
export async function createDraft(req: DraftRequest): Promise<DraftResponse> {
  let res: Response;
  try {
    res = await fetch("/api/draft", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(req),
    });
  } catch {
    throw new Error("Koneksi bermasalah. Cek internet lalu coba lagi ya.");
  }
  if (res.ok) return res.json();

  const body = (await res.json().catch(() => null)) as { error?: { message?: string } } | null;
  if (res.status === 429) throw new Error("Batas 30 draf per jam sudah tercapai. Coba lagi nanti ya.");
  if (res.status === 400 && body?.error?.message) throw new Error(`Input belum pas: ${body.error.message}.`);
  throw new Error("Draf gagal dibuat. Coba lagi sebentar lagi ya.");
}
