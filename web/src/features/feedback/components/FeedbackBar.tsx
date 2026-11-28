"use client";

import { useState } from "react";
import { ThumbsDown, ThumbsUp } from "lucide-react";
import { sendFeedback, type Rating } from "../api.ts";

/** 👍/👎 per draf (M8). Pilih rating → opsional centang bagikan teks → Kirim. */
export function FeedbackBar({
  draftId,
  input,
  output,
  copied,
}: {
  draftId: string;
  input: string;
  output: string;
  copied: boolean;
}) {
  const [rating, setRating] = useState<Rating | null>(null);
  const [share, setShare] = useState(false);
  const [state, setState] = useState<"idle" | "sending" | "sent">("idle");
  const [error, setError] = useState("");

  const send = async () => {
    if (!rating) return;
    setState("sending");
    setError("");
    try {
      await sendFeedback({ draftId, rating, copied, shareText: share, input, output });
      setState("sent");
    } catch (e) {
      setError(e instanceof Error ? e.message : "Masukan gagal terkirim.");
      setState("idle");
    }
  };

  if (state === "sent") {
    return (
      <p className="feedback" role="status">
        Makasih atas masukanmu!
      </p>
    );
  }

  return (
    <div className="feedback-wrap">
      <div className="feedback" role="group" aria-label="Nilai draf ini">
        <span>Draf ini membantu?</span>
        <button type="button" className="fb-btn" aria-pressed={rating === 1} aria-label="Membantu" onClick={() => setRating(1)}>
          <ThumbsUp size={16} aria-hidden />
        </button>
        <button type="button" className="fb-btn" aria-pressed={rating === -1} aria-label="Kurang membantu" onClick={() => setRating(-1)}>
          <ThumbsDown size={16} aria-hidden />
        </button>
      </div>
      {rating && (
        <div className="fb-panel enter">
          <label className="fb-share">
            <input type="checkbox" checked={share} onChange={(e) => setShare(e.target.checked)} />
            Bagikan teks pesan &amp; draf ini untuk perbaikan DrafDulu (opsional)
          </label>
          <button type="button" className="chip" onClick={send} disabled={state === "sending"}>
            {state === "sending" ? "Mengirim…" : "Kirim masukan"}
          </button>
          {error && (
            <span className="fb-error" role="alert">
              {error}
            </span>
          )}
        </div>
      )}
    </div>
  );
}
