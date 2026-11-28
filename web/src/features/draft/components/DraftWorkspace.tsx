"use client";

import { useEffect, useRef, useState } from "react";
import { Columns2, Menu, PanelLeft, Pencil, Plus } from "lucide-react";
import { useToast } from "@/shared/ui/Toast";
import { useDraft } from "../hooks/useDraft";
import { modeLabel, type Mode } from "../types.ts";
import { Composer } from "./Composer";
import { CompareCanvas } from "./CompareCanvas";
import { DraftCard } from "./DraftCard";
import { EmptyWorkspace } from "./EmptyWorkspace";

export function DraftWorkspace() {
  const { mode, setMode, turns, loading, submit, revise, reset } = useDraft();
  const { toast, node: toastNode } = useToast();
  const [sideClosed, setSideClosed] = useState(false);
  const [drawerOpen, setDrawerOpen] = useState(false);
  const [canvasOpen, setCanvasOpen] = useState(false);
  const [finalAt, setFinalAt] = useState<number | null>(null);
  const scrollRef = useRef<HTMLDivElement>(null);

  const versions = turns.flatMap((t) => (t.result ? [t.result.draft] : []));
  const title = turns[0]?.label ?? "Draf baru";
  const isFinal = finalAt !== null && finalAt === versions.length;

  useEffect(() => {
    scrollRef.current?.scrollTo({ top: scrollRef.current.scrollHeight, behavior: "smooth" });
  }, [turns]);

  useEffect(() => {
    const onKey = (e: KeyboardEvent) => {
      if (e.key !== "Escape") return;
      setDrawerOpen(false);
      setCanvasOpen(false);
    };
    document.addEventListener("keydown", onKey);
    return () => document.removeEventListener("keydown", onKey);
  }, []);

  const copy = (text: string) => {
    navigator.clipboard?.writeText(text).then(
      () => toast("Tersalin ke clipboard"),
      () => toast("Gagal menyalin, salin manual ya"),
    );
  };

  const startNew = () => {
    reset();
    setCanvasOpen(false);
    setDrawerOpen(false);
    setFinalAt(null);
  };

  const pick = (text: string, m: Mode) => {
    setMode(m);
    submit(text, m);
  };

  let v = 0;

  return (
    <div className={`app${sideClosed ? " side-closed" : ""}${drawerOpen ? " drawer-open" : ""}`}>
      <nav className="sidebar" aria-label="Riwayat draf">
        <div className="brand">
          {/* eslint-disable-next-line @next/next/no-img-element */}
          <img src="/mark.svg" width={28} height={28} alt="" />
          <span>
            Draf<b>Dulu</b>
          </span>
          <button
            type="button"
            className="icon-btn desktop-only"
            style={{ marginLeft: "auto" }}
            onClick={() => setSideClosed(true)}
            aria-label="Tutup sidebar"
          >
            <PanelLeft size={18} aria-hidden />
          </button>
        </div>
        <button type="button" className="btn" style={{ justifyContent: "flex-start" }} onClick={startNew}>
          <Plus size={16} aria-hidden />
          Draf baru
        </button>
        {turns.length > 0 && (
          <>
            <p className="hist-label">Sesi ini</p>
            <button type="button" className="hist-item active" onClick={() => setDrawerOpen(false)}>
              <span>{title}</span>
              {isFinal && <span className="badge">Final</span>}
            </button>
          </>
        )}
      </nav>
      <div
        className={`scrim${drawerOpen || canvasOpen ? " show" : ""} ${canvasOpen && !drawerOpen ? "mobile-only" : ""}`}
        onClick={() => {
          setDrawerOpen(false);
          setCanvasOpen(false);
        }}
      />

      <main className="main">
        <header className="topbar">
          <button type="button" className="icon-btn mobile-only" onClick={() => setDrawerOpen(true)} aria-label="Buka riwayat">
            <Menu size={22} aria-hidden />
          </button>
          {sideClosed && (
            <button type="button" className="icon-btn desktop-only" onClick={() => setSideClosed(false)} aria-label="Buka sidebar">
              <PanelLeft size={18} aria-hidden />
            </button>
          )}
          <span className="title">{title}</span>
          <span className="mode-tag desktop-only">Mode {modeLabel(mode)}</span>
          {versions.length >= 2 && (
            <button type="button" className="btn" onClick={() => setCanvasOpen(true)} aria-label="Bandingkan versi">
              <Columns2 size={16} aria-hidden />
              <span className="desktop-only">Bandingkan di Canvas</span>
            </button>
          )}
          <button type="button" className="icon-btn mobile-only" onClick={startNew} aria-label="Draf baru">
            <Pencil size={20} aria-hidden />
          </button>
        </header>

        <div className="body">
          <section className="thread-col">
            <div className="scroll" ref={scrollRef}>
              <div className="wrap">
                {turns.length === 0 ? (
                  <EmptyWorkspace onPick={pick} />
                ) : (
                  turns.map((t, i) => {
                    const isLast = i === turns.length - 1;
                    return (
                      <div key={i} style={{ display: "flex", flexDirection: "column", gap: 20 }}>
                        <div className="bubble enter">{t.label}</div>
                        {t.result ? (
                          <DraftCard
                            version={++v}
                            mode={t.mode}
                            text={t.result.draft}
                            tips={t.result.tips}
                            latest={v === versions.length}
                            busy={loading}
                            onRevise={revise}
                            onCopy={copy}
                          />
                        ) : t.error ? (
                          <div className="error-box enter" role="alert">
                            {t.error}
                          </div>
                        ) : (
                          isLast && <div className="skeleton" role="status" aria-label="Menyusun draf" />
                        )}
                      </div>
                    );
                  })
                )}
              </div>
            </div>

            <Composer mode={mode} onModeChange={setMode} onSubmit={(text) => submit(text)} disabled={loading} />
          </section>

          {canvasOpen && versions.length >= 2 && (
            <CompareCanvas
              first={versions[0]}
              last={versions.at(-1)!}
              lastVersion={versions.length}
              final={isFinal}
              onFinal={() => setFinalAt(versions.length)}
              onClose={() => setCanvasOpen(false)}
              onCopy={copy}
            />
          )}
        </div>
      </main>
      {toastNode}
    </div>
  );
}
