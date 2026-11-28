import { test } from "node:test";
import assert from "node:assert/strict";
import { pwScore, safeNext, validateLogin, validateRegister } from "../validation.ts";

test("validateLogin menandai email & kata sandi tidak valid", () => {
  assert.deepEqual(validateLogin({ email: "rani@kampus.ac.id", password: "rahasia123", remember: true }), {
    email: false,
    password: false,
  });
  assert.deepEqual(validateLogin({ email: "rani@", password: "pendek", remember: false }), {
    email: true,
    password: true,
  });
});

test("validateRegister: kata sandi wajib ≥8 dan ada angka, terms wajib", () => {
  const ok = { name: "Rani", email: "rani@kampus.ac.id", level: "Mahasiswa S1", institution: "", password: "rahasia123", terms: true };
  assert.ok(Object.values(validateRegister(ok)).every((bad) => !bad));
  assert.equal(validateRegister({ ...ok, password: "rahasiasekali" }).password, true);
  assert.equal(validateRegister({ ...ok, terms: false }).terms, true);
  assert.equal(validateRegister({ ...ok, name: "  " }).name, true);
  assert.equal(validateRegister({ ...ok, level: "" }).level, true);
});

test("pwScore naik sesuai variasi karakter", () => {
  assert.equal(pwScore(""), 0);
  assert.equal(pwScore("abc"), 1);
  assert.equal(pwScore("abcdefg1"), 2);
  assert.equal(pwScore("Abcdefg1"), 3);
  assert.equal(pwScore("Abcdefg1!"), 4);
});

test("safeNext menolak redirect ke luar situs", () => {
  assert.equal(safeNext("/workspace"), "/workspace");
  assert.equal(safeNext(null), "/workspace");
  assert.equal(safeNext("//evil.com"), "/workspace");
  assert.equal(safeNext("/\\evil.com"), "/workspace");
  assert.equal(safeNext("https://evil.com"), "/workspace");
});
