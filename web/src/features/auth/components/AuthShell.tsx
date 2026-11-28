import Link from "next/link";
import { Check, ChevronLeft } from "lucide-react";
import { Brand } from "@/shared/ui/Brand";

/** Kerangka halaman Masuk/Daftar: panel gelap di kiri (desktop), form di kanan. */
export function AuthShell({
  title,
  desc,
  points,
  note,
  children,
}: {
  title: string;
  desc: string;
  points: string[];
  note: string;
  children: React.ReactNode;
}) {
  return (
    <div className="site">
      <div className="auth">
        <aside className="auth-side">
          <Brand inverse />
          <div>
            <h2>{title}</h2>
            <p style={{ marginTop: 12 }}>{desc}</p>
            <div className="auth-points">
              {points.map((p) => (
                <div key={p}>
                  <Check size={18} aria-hidden style={{ flexShrink: 0, marginTop: 2 }} />
                  {p}
                </div>
              ))}
            </div>
          </div>
          <small>{note}</small>
        </aside>

        <main className="auth-main">
          <div className="auth-top">
            <Brand size={28} />
            <Link className="back" href="/">
              <ChevronLeft size={16} aria-hidden />
              Beranda
            </Link>
          </div>
          <div className="auth-form-wrap">{children}</div>
          <footer className="auth-foot">
            <span>© 2026 DrafDulu</span>
            <span>
              <a href="#">Privasi</a> · <a href="#">Ketentuan</a>
            </span>
          </footer>
        </main>
      </div>
    </div>
  );
}
