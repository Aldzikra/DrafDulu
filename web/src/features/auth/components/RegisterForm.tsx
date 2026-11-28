"use client";

import { useRef, useState } from "react";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { useToast } from "@/shared/ui/Toast";
import { register } from "../api.ts";
import { LEVELS, pwScore, validateRegister, type RegisterInput } from "../validation.ts";
import { shake } from "../motion.ts";
import { Field, PasswordInput, SubmitButton } from "./fields";

export function RegisterForm() {
  const router = useRouter();
  const { toast, node: toastNode } = useToast();
  const formRef = useRef<HTMLFormElement>(null);
  const [d, setD] = useState<RegisterInput>({ name: "", email: "", level: "", institution: "", password: "", terms: false });
  const [bad, setBad] = useState<Partial<Record<keyof RegisterInput, boolean>>>({});
  const [alert, setAlert] = useState("");
  const [busy, setBusy] = useState(false);

  const set = <K extends keyof RegisterInput>(k: K, v: RegisterInput[K]) => {
    setD((x) => ({ ...x, [k]: v }));
    setBad((b) => ({ ...b, [k]: false }));
  };

  const submit = async (e: React.FormEvent) => {
    e.preventDefault();
    setAlert("");
    const errs = validateRegister(d);
    setBad(errs);
    if (Object.values(errs).some(Boolean)) {
      shake(formRef.current);
      requestAnimationFrame(() => formRef.current?.querySelector<HTMLElement>("[aria-invalid=true]")?.focus());
      return;
    }
    setBusy(true);
    try {
      const { terms: _terms, ...body } = d; // eslint-disable-line @typescript-eslint/no-unused-vars
      await register(body);
      toast("Akun dibuat. Cek email untuk verifikasi.");
      setTimeout(() => router.replace("/workspace"), 1200);
    } catch (err) {
      setAlert(err instanceof Error ? err.message : "Gagal membuat akun.");
      shake(formRef.current);
      setBusy(false);
    }
  };

  return (
    <form className="auth-card" ref={formRef} noValidate onSubmit={submit}>
      <div>
        <h1>Buat akun</h1>
        <p className="sub">Kurang dari satu menit.</p>
      </div>
      {alert && (
        <div className="alert show" role="alert">
          {alert}
        </div>
      )}
      <Field label="Nama lengkap" htmlFor="rg-name" invalid={bad.name} error="Nama wajib diisi.">
        <input
          className="input"
          id="rg-name"
          maxLength={35}
          autoComplete="name"
          autoFocus
          value={d.name}
          onChange={(e) => set("name", e.target.value)}
          aria-invalid={!!bad.name}
        />
      </Field>
      <Field label="Email" htmlFor="rg-email" invalid={bad.email} error="Masukkan email yang valid.">
        <input
          className="input"
          id="rg-email"
          maxLength={50}
          type="email"
          autoComplete="email"
          placeholder="nama@kampus.ac.id"
          value={d.email}
          onChange={(e) => set("email", e.target.value)}
          aria-invalid={!!bad.email}
        />
      </Field>
      <div className="grid-2">
        <Field label="Jenjang" htmlFor="rg-level" invalid={bad.level} error="Pilih jenjangmu.">
          <select
            className="input"
            id="rg-level"
            value={d.level}
            onChange={(e) => set("level", e.target.value)}
            aria-invalid={!!bad.level}
          >
            <option value="">Pilih…</option>
            {LEVELS.map((l) => (
              <option key={l}>{l}</option>
            ))}
          </select>
        </Field>
        <Field
          label={
            <>
              Sekolah / kampus <span style={{ color: "var(--text-3)", fontWeight: 400 }}>(opsional)</span>
            </>
          }
          htmlFor="rg-inst"
        >
          <input
            className="input"
            id="rg-inst"
          maxLength={60}
            autoComplete="organization"
            value={d.institution}
            onChange={(e) => set("institution", e.target.value)}
          />
        </Field>
      </div>
      <Field
        label="Kata sandi"
        htmlFor="rg-pw"
        invalid={bad.password}
        error="Kata sandi minimal 8 karakter dan mengandung angka."
      >
        <PasswordInput
          id="rg-pw"
          autoComplete="new-password"
          value={d.password}
          onChange={(e) => set("password", e.target.value)}
          aria-invalid={!!bad.password}
          aria-describedby="pw-hint"
        />
        <div className="meter" data-score={pwScore(d.password)} aria-hidden>
          <span />
          <span />
          <span />
          <span />
        </div>
        <span className="hint" id="pw-hint">
          Minimal 8 karakter, campur huruf dan angka.
        </span>
      </Field>
      <Field label={null} htmlFor="rg-terms" invalid={bad.terms} error="Centang persetujuan untuk melanjutkan.">
        <label className="check">
          <input
            type="checkbox"
            id="rg-terms"
            checked={d.terms}
            onChange={(e) => set("terms", e.target.checked)}
            aria-invalid={!!bad.terms}
          />
          Saya setuju dengan Ketentuan &amp; Kebijakan Privasi, dan memakai DrafDulu sesuai aturan akademik
          sekolah/kampus saya.
        </label>
      </Field>
      <SubmitButton busy={busy}>Buat akun</SubmitButton>
      <p className="switch">
        Sudah punya akun?{" "}
        <Link className="link" href="/login">
          Masuk
        </Link>
      </p>
      <p className="legal">Dengan mendaftar, kamu akan menerima email verifikasi.</p>
      {toastNode}
    </form>
  );
}
