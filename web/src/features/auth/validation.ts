// Validasi di sini hanya UX. Validasi otoritatif tetap di Go (dto.Validate()).

export const EMAIL_RE = /^[^\s@]+@[^\s@]+\.[^\s@]+$/;

export const LEVELS = ["SMA / SMK / MA", "Mahasiswa D3 / D4", "Mahasiswa S1", "Pascasarjana"] as const;

export interface LoginInput {
  email: string;
  password: string;
  remember: boolean;
}

export interface RegisterInput {
  name: string;
  email: string;
  level: string;
  institution: string;
  password: string;
  terms: boolean;
}

/** Field yang tidak valid → true. */
export function validateLogin(d: LoginInput) {
  return { email: !EMAIL_RE.test(d.email), password: d.password.length < 8 };
}

export function validateRegister(d: RegisterInput) {
  return {
    name: !d.name.trim(),
    email: !EMAIL_RE.test(d.email),
    level: !d.level,
    password: d.password.length < 8 || !/\d/.test(d.password),
    terms: !d.terms,
  };
}

/** Kekuatan kata sandi 0–4 untuk meter. */
export function pwScore(v: string): number {
  if (!v) return 0;
  let s = 0;
  if (v.length >= 8) s++;
  if (/\d/.test(v) && /[a-zA-Z]/.test(v)) s++;
  if (/[A-Z]/.test(v) && /[a-z]/.test(v)) s++;
  if (v.length >= 12 || /[^a-zA-Z0-9]/.test(v)) s++;
  return Math.max(1, s);
}

/** Hanya path internal ("/workspace", bukan "//evil.com" atau "https://…") → cegah open redirect. */
export function safeNext(next: string | null): string {
  return next && next.startsWith("/") && !next.startsWith("//") && !next.startsWith("/\\") ? next : "/workspace";
}
