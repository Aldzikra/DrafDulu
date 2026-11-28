"use client";

import { useRef, useState } from "react";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { useToast } from "@/shared/ui/Toast";
import { login } from "../api.ts";
import { safeNext, validateLogin, type LoginInput } from "../validation.ts";
import { shake } from "../motion.ts";
import { Field, PasswordInput, SubmitButton } from "./fields";

export function LoginForm() {
  const router = useRouter();
  const { toast, node: toastNode } = useToast();
  const formRef = useRef<HTMLFormElement>(null);
  const [d, setD] = useState<LoginInput>({ email: "", password: "", remember: true });
  const [bad, setBad] = useState<Partial<Record<keyof LoginInput, boolean>>>({});
  const [alert, setAlert] = useState("");
  const [busy, setBusy] = useState(false);

  const set = <K extends keyof LoginInput>(k: K, v: LoginInput[K]) => {
    setD((x) => ({ ...x, [k]: v }));
    setBad((b) => ({ ...b, [k]: false }));
  };

  const submit = async (e: React.FormEvent) => {
    e.preventDefault();
    setAlert("");
    const errs = validateLogin(d);
    setBad(errs);
    if (errs.email || errs.password) {
      shake(formRef.current);
      requestAnimationFrame(() => formRef.current?.querySelector<HTMLElement>("[aria-invalid=true]")?.focus());
      return;
    }
    setBusy(true);
    try {
      await login(d);
      router.replace(safeNext(new URLSearchParams(window.location.search).get("next")));
    } catch (err) {
      setAlert(err instanceof Error ? err.message : "Gagal masuk.");
      shake(formRef.current);
      setBusy(false);
    }
  };

  return (
    <form className="auth-card" ref={formRef} noValidate onSubmit={submit}>
      <div>
        <h1>Masuk</h1>
        <p className="sub">Pakai email sekolah atau kampusmu.</p>
      </div>
      {alert && (
        <div className="alert show" role="alert">
          {alert}
        </div>
      )}
      <Field label="Email" htmlFor="li-email" invalid={bad.email} error="Masukkan email yang valid.">
        <input
          className="input"
          id="li-email"
          type="email"
          autoComplete="email"
          placeholder="nama@kampus.ac.id"
          autoFocus
          value={d.email}
          onChange={(e) => set("email", e.target.value)}
          aria-invalid={!!bad.email}
        />
      </Field>
      <Field
        label="Kata sandi"
        htmlFor="li-pw"
        invalid={bad.password}
        error="Kata sandi minimal 8 karakter."
        extra={
          <a
            className="link"
            href="#"
            style={{ fontWeight: 400, color: "var(--text-2)" }}
            onClick={(e) => {
              e.preventDefault();
              // PHASE3: halaman /lupa-sandi → POST /api/auth/forgot
              toast("Reset kata sandi segera hadir.");
            }}
          >
            Lupa kata sandi?
          </a>
        }
      >
        <PasswordInput
          id="li-pw"
          autoComplete="current-password"
          value={d.password}
          onChange={(e) => set("password", e.target.value)}
          aria-invalid={!!bad.password}
        />
      </Field>
      <label className="check">
        <input type="checkbox" checked={d.remember} onChange={(e) => set("remember", e.target.checked)} />
        Ingat saya di perangkat ini
      </label>
      <SubmitButton busy={busy}>Masuk</SubmitButton>
      <div className="divider">atau</div>
      <Link className="btn btn-lg btn-block" href="/workspace">
        Coba tanpa akun
      </Link>
      <p className="switch">
        Belum punya akun?{" "}
        <Link className="link" href="/register">
          Daftar gratis
        </Link>
      </p>
      {toastNode}
    </form>
  );
}
