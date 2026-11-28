import { test } from "node:test";
import assert from "node:assert/strict";
import { feedbackBody } from "../api.ts";

const base = { draftId: "d-1", rating: -1 as const, copied: true, input: "pak mau bimbingan", output: "Selamat pagi, Pak." };

test("tanpa centang bagikan: teks pengguna TIDAK ikut terkirim", () => {
  const body = feedbackBody({ ...base, shareText: false });
  assert.deepEqual(body, { draft_id: "d-1", rating: -1, copied: true, share_text: false });
  assert.ok(!JSON.stringify(body).includes("bimbingan"));
});

test("dengan centang bagikan: input & output ikut", () => {
  const body = feedbackBody({ ...base, shareText: true });
  assert.equal(body.share_text, true);
  assert.equal(body.input_text, "pak mau bimbingan");
  assert.equal(body.output_text, "Selamat pagi, Pak.");
});
