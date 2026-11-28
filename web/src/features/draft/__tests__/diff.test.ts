import { test } from "node:test";
import assert from "node:assert/strict";
import { wordCount, wordDiff } from "../diff.ts";
import { localRFC3339 } from "../api.ts";

const join = (parts: { text: string }[]) => parts.map((p) => p.text).join("");

test("wordDiff menandai kata terhapus dan tambahan, teks asli tetap utuh", () => {
  const a = "Mohon maaf mengganggu. Saya Budi, NIM 123.";
  const b = "Saya Budi (NIM 123). Terima kasih.";
  const { left, right } = wordDiff(a, b);
  assert.equal(join(left), a);
  assert.equal(join(right), b);
  assert.ok(left.some((p) => p.kind === "del" && p.text.includes("Mohon")));
  assert.ok(right.some((p) => p.kind === "add" && p.text.includes("Terima")));
  assert.ok(left.some((p) => p.kind === "same" && p.text.includes("Saya")));
});

test("wordDiff teks sama tidak menghasilkan del/add", () => {
  const { left, right } = wordDiff("halo pak", "halo pak");
  assert.deepEqual(left, [{ text: "halo pak", kind: "same" }]);
  assert.deepEqual(right, left);
});

test("wordCount mengabaikan spasi ganda", () => {
  assert.equal(wordCount("  satu  dua\ntiga "), 3);
});

test("localRFC3339 berformat RFC3339 dengan offset", () => {
  assert.match(localRFC3339(), /^\d{4}-\d\d-\d\dT\d\d:\d\d:\d\d[+-]\d\d:\d\d$/);
});
