export interface Profile {
  nama: string;
  nim: string;
  kelas: string;
  dosen: string;
}

const KEY = "drafdulu_profile";
export const emptyProfile: Profile = { nama: "", nim: "", kelas: "", dosen: "" };

// Profil hanya hidup di localStorage browser (AGENTS.md § Privasi).
// PHASE3: bila login, profil + preferensi gaya tulisan dibaca dari GET /api/me; localStorage
// jadi fallback untuk pengguna tanpa akun. Bentuk `Profile` dipertahankan agar UI tidak berubah.
export function loadProfile(): Profile {
  try {
    return { ...emptyProfile, ...JSON.parse(localStorage.getItem(KEY) ?? "{}") };
  } catch {
    return emptyProfile;
  }
}

export function saveProfile(p: Profile): void {
  localStorage.setItem(KEY, JSON.stringify(p));
}
