export interface Profile {
  nama: string;
  nim: string;
  kelas: string;
  dosen: string;
}

const KEY = "drafdulu_profile";
export const emptyProfile: Profile = { nama: "", nim: "", kelas: "", dosen: "" };

// Profil hanya hidup di localStorage browser (AGENTS.md § Privasi).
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
