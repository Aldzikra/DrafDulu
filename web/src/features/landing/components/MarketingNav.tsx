"use client";

import { useEffect, useState } from "react";
import Link from "next/link";
import { Menu } from "lucide-react";
import { Brand } from "@/shared/ui/Brand";

const LINKS = [
  { href: "#fitur", label: "Mode" },
  { href: "#contoh", label: "Contoh" },
  { href: "#berikutnya", label: "Segera hadir" },
];

export function MarketingNav() {
  const [open, setOpen] = useState(false);
  const [scrolled, setScrolled] = useState(false);

  useEffect(() => {
    const onScroll = () => setScrolled(window.scrollY > 8);
    const onKey = (e: KeyboardEvent) => e.key === "Escape" && setOpen(false);
    addEventListener("scroll", onScroll, { passive: true });
    addEventListener("keydown", onKey);
    return () => {
      removeEventListener("scroll", onScroll);
      removeEventListener("keydown", onKey);
    };
  }, []);

  const links = LINKS.map((l) => (
    <a key={l.href} href={l.href} onClick={() => setOpen(false)}>
      {l.label}
    </a>
  ));

  return (
    <header className={`nav${scrolled ? " scrolled" : ""}${open ? " open" : ""}`}>
      <div className="container nav-in">
        <Brand />
        <nav className="nav-links" aria-label="Navigasi utama">
          {links}
        </nav>
        <div className="nav-cta">
          <Link className="btn" href="/login">
            Masuk
          </Link>
          <Link className="btn btn-ink" href="/register">
            Daftar gratis
          </Link>
        </div>
        <button
          type="button"
          className="menu-btn"
          aria-label={open ? "Tutup menu" : "Buka menu"}
          aria-expanded={open}
          aria-controls="mobile-menu"
          onClick={() => setOpen((o) => !o)}
        >
          <Menu size={22} aria-hidden />
        </button>
      </div>
      <div className="mobile-menu" id="mobile-menu">
        {links}
        <Link className="btn" href="/login">
          Masuk
        </Link>
        <Link className="btn btn-ink" href="/register">
          Daftar gratis
        </Link>
      </div>
    </header>
  );
}
