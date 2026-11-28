"use client";

import { useState } from "react";
import { Eye, EyeOff } from "lucide-react";

export function Field({
  label,
  htmlFor,
  invalid,
  error,
  extra,
  children,
}: {
  label: React.ReactNode;
  htmlFor: string;
  invalid?: boolean;
  error?: string;
  extra?: React.ReactNode; // mis. link "Lupa kata sandi?" di samping label
  children: React.ReactNode;
}) {
  const lbl = label ? <label htmlFor={htmlFor}>{label}</label> : null;
  return (
    <div className={`field${invalid ? " invalid" : ""}`}>
      {extra ? (
        <div className="row-between">
          {lbl}
          {extra}
        </div>
      ) : (
        lbl
      )}
      {children}
      {error && (
        <span className="err" id={`${htmlFor}-err`}>
          {error}
        </span>
      )}
    </div>
  );
}

export function PasswordInput(props: React.InputHTMLAttributes<HTMLInputElement>) {
  const [show, setShow] = useState(false);
  return (
    <div className="control">
      <input {...props} className="input" type={show ? "text" : "password"} style={{ paddingRight: 52 }} />
      <button
        type="button"
        className="pw-toggle"
        onClick={() => setShow((s) => !s)}
        aria-label={show ? "Sembunyikan kata sandi" : "Tampilkan kata sandi"}
      >
        {show ? <EyeOff size={18} aria-hidden /> : <Eye size={18} aria-hidden />}
      </button>
    </div>
  );
}

export function SubmitButton({ busy, children }: { busy: boolean; children: React.ReactNode }) {
  return (
    <button className={`btn btn-ink btn-lg btn-block${busy ? " loading" : ""}`} type="submit" disabled={busy}>
      <span className="spinner" />
      <span className="btn-label">{children}</span>
    </button>
  );
}
