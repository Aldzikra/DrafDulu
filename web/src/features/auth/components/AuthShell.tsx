import Link from "next/link";
import { ChevronLeft } from "lucide-react";
import { Brand } from "@/shared/ui/Brand";
import { AuthSideCopy } from "./AuthSideCopy";

/** Kerangka Masuk/Daftar: panel gelap di kiri (desktop), form di kanan. Dipakai di app/(auth)/layout.tsx. */
export function AuthShell({ children }: { children: React.ReactNode }) {
  return (
    <div className="site">
      <div className="auth">
        <aside className="auth-side">
          <Brand inverse />
          <AuthSideCopy />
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
