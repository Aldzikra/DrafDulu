import type { LoginInput, RegisterInput } from "./validation.ts";

// Kontrak (backend Go, internal/auth/ — dikerjakan terpisah):
//   POST /api/auth/login    {email,password,remember}               → 200 + cookie sesi httpOnly; 401 salah
//   POST /api/auth/register {name,email,level,institution,password} → 201 + cookie sesi httpOnly; 409 email terdaftar
// Same-origin lewat rewrites, jadi cookie ikut otomatis. Jangan simpan token di localStorage.

async function post(path: string, body: unknown, errors: Record<number, string>): Promise<void> {
  let res: Response;
  try {
    res = await fetch(path, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      credentials: "same-origin",
      body: JSON.stringify(body),
    });
  } catch {
    throw new Error("Koneksi bermasalah. Cek internet lalu coba lagi ya.");
  }
  if (res.ok) return;
  if (errors[res.status]) throw new Error(errors[res.status]);
  if (res.status === 429) throw new Error("Terlalu banyak percobaan. Tunggu sebentar lalu coba lagi.");
  const msg = ((await res.json().catch(() => null)) as { error?: { message?: string } } | null)?.error?.message;
  if (res.status === 400 && msg) throw new Error(msg);
  throw new Error("Layanan sedang bermasalah. Coba lagi nanti ya.");
}

export function login(d: LoginInput) {
  return post("/api/auth/login", d, { 401: "Email atau kata sandi salah. Coba lagi." });
}

export function register(d: Omit<RegisterInput, "terms">) {
  return post("/api/auth/register", d, { 409: "Email sudah terdaftar. Coba masuk." });
}
