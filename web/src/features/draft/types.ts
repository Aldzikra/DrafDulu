export type Mode = "dosen" | "mahasiswa" | "pengumuman" | "perbaiki";
export type Variant = "default" | "shorter" | "longer" | "regenerate";
export type Formality = "santai" | "netral" | "formal";

export const MODES: { id: Mode; label: string }[] = [
  { id: "dosen", label: "Dosen" },
  { id: "mahasiswa", label: "Mahasiswa" },
  { id: "pengumuman", label: "Pengumuman" },
  { id: "perbaiki", label: "Perbaiki" },
];

export const modeLabel = (m: Mode) => MODES.find((x) => x.id === m)?.label ?? m;

export const MAX_INPUT = 1000;

export interface Tip {
  code: string;
  message: string;
}

export interface DraftRequest {
  mode: Mode;
  input: string;
  formality?: Formality;
  variant?: Variant;
  profile?: { nama: string; nim: string; kelas: string; dosen: string };
  client_time?: string;
}

export interface DraftResponse {
  draft_id: string;
  draft: string;
  tips: Tip[];
  changes: string[];
}

/** Satu giliran di thread: bubble pengguna + hasil draf (atau error). */
export interface Turn {
  label: string;
  input: string; // teks yang benar-benar dikirim ke API (untuk feedback "bagikan teks")
  mode: Mode;
  result?: DraftResponse;
  error?: string;
}
