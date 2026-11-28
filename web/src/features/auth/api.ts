import type { LoginInput, RegisterInput } from "./validation.ts";

// Kontrak (backend Go, internal/auth/):
//   POST /api/auth/login    {email,password}                         → 200 {token,user}; 401 salah
//   POST /api/auth/register {full_name,email,jenjang,sekolah,password} → 201 user; 409 email terdaftar
//   Error: {"error": "<pesan>"} (bahasa Inggris/validator → tidak ditampilkan mentah).
// Same-origin lewat rewrites. Token sengaja tidak disimpan di localStorage (XSS);
// PHASE3: backend set cookie httpOnly saat login, lalu credentials ikut otomatis.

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
  if (res.status === 400) throw new Error("Data belum valid. Cek lagi isianmu ya.");
  throw new Error("Layanan sedang bermasalah. Coba lagi nanti ya.");
}

export function login(d: LoginInput) {
  return post("/api/auth/login", { email: d.email, password: d.password }, { 401: "Email atau kata sandi salah. Coba lagi." });
}

export function register(d: Omit<RegisterInput, "terms">) {
  const body = { full_name: d.name, email: d.email, jenjang: d.level, sekolah: d.institution, password: d.password };
  return post("/api/auth/register", body, { 409: "Email sudah terdaftar. Coba masuk." });
}
