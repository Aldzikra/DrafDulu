"use client";

import { useState } from "react";
import { ArrowUp } from "lucide-react";
import { MAX_INPUT, type Mode } from "../types.ts";
import { ModeTabs } from "./ModeTabs";

export function Composer({
  mode,
  onModeChange,
  onSubmit,
  disabled,
}: {
  mode: Mode;
  onModeChange: (m: Mode) => void;
  onSubmit: (text: string) => void;
  disabled: boolean;
}) {
  const [text, setText] = useState("");
  const canSend = !disabled && text.trim().length > 0;

  const send = () => {
    if (!canSend) return;
    onSubmit(text.trim());
    setText("");
  };

  return (
    <div className="composer-area">
      <div className="wrap">
        <ModeTabs mode={mode} onChange={onModeChange} />
        <form
          className="composer"
          onSubmit={(e) => {
            e.preventDefault();
            send();
          }}
        >
          <label htmlFor="input" className="sr-only">
            Tulis maksud pesanmu
          </label>
          <textarea
            id="input"
            rows={1}
            maxLength={MAX_INPUT}
            placeholder="Tulis seadanya, misal: pak mau bimbingan bab 3…"
            value={text}
            onChange={(e) => {
              setText(e.target.value);
              e.target.style.height = "auto";
              e.target.style.height = `${Math.min(e.target.scrollHeight, 160)}px`;
            }}
            onKeyDown={(e) => {
              if (e.key === "Enter" && !e.shiftKey && !e.nativeEvent.isComposing) {
                e.preventDefault();
                send();
              }
            }}
          />
          <button className="send" type="submit" aria-label="Buat draf" disabled={!canSend}>
            <ArrowUp size={18} strokeWidth={2.4} aria-hidden />
          </button>
        </form>
        {text.length > 0 && (
          <p className={`counter${text.length > MAX_INPUT * 0.9 ? " near" : ""}`}>
            {text.length}/{MAX_INPUT}
          </p>
        )}
        <p className="disclaimer">Draf dibuat AI. Periksa dulu sebelum dikirim. Enter = kirim · Shift+Enter = baris baru</p>
      </div>
    </div>
  );
}
