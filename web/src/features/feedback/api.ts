export type Rating = 1 | -1;

export interface FeedbackInput {
  draftId: string;
  rating: Rating;
  copied: boolean;
  shareText: boolean;
  input: string;
  output: string;
}

/**
 * Body POST /api/feedback (ARCHITECTURE §3). Teks pesan & draf HANYA ikut bila pengguna
 * mencentang "bagikan teks" (AGENTS.md § Privasi) — selain itu cukup metadata.
 */
export function feedbackBody(f: FeedbackInput) {
  return {
    draft_id: f.draftId,
    rating: f.rating,
    copied: f.copied,
    share_text: f.shareText,
    ...(f.shareText && { input_text: f.input, output_text: f.output }),
  };
}

export async function sendFeedback(f: FeedbackInput): Promise<void> {
  let res: Response;
  try {
    res = await fetch("/api/feedback", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(feedbackBody(f)),
    });
  } catch {
    throw new Error("Koneksi bermasalah. Coba lagi ya.");
  }
  if (res.status === 429) throw new Error("Terlalu banyak permintaan. Coba lagi nanti.");
  if (!res.ok) throw new Error("Masukan gagal terkirim. Coba lagi ya.");
}
