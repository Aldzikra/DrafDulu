export type Part = { text: string; kind: "same" | "del" | "add" };

export const wordCount = (s: string) => s.split(/\s+/).filter(Boolean).length;

/**
 * Diff per kata (LCS) untuk Canvas banding: `left` berisi bagian terhapus, `right` bagian tambahan.
 * ponytail: O(n·m) memori; cukup untuk draf ≤ beberapa ratus kata, ganti ke Myers bila teks panjang.
 */
export function wordDiff(a: string, b: string): { left: Part[]; right: Part[] } {
  // Token = kata + spasi sesudahnya; dibandingkan tanpa spasi agar "Budi " ≡ "Budi\n".
  const A = a.match(/\S+\s*/g) ?? [];
  const B = b.match(/\S+\s*/g) ?? [];
  const eq = (i: number, j: number) => A[i].trimEnd() === B[j].trimEnd();
  const L = Array.from({ length: A.length + 1 }, () => new Array<number>(B.length + 1).fill(0));
  for (let i = A.length - 1; i >= 0; i--)
    for (let j = B.length - 1; j >= 0; j--)
      L[i][j] = eq(i, j) ? L[i + 1][j + 1] + 1 : Math.max(L[i + 1][j], L[i][j + 1]);

  const left: Part[] = [];
  const right: Part[] = [];
  const push = (arr: Part[], text: string, kind: Part["kind"]) => {
    const last = arr.at(-1);
    if (last?.kind === kind) last.text += text;
    else arr.push({ text, kind });
  };

  let i = 0;
  let j = 0;
  while (i < A.length || j < B.length) {
    if (i < A.length && j < B.length && eq(i, j)) {
      push(left, A[i], "same");
      push(right, B[j], "same");
      i++;
      j++;
    } else if (j < B.length && (i === A.length || L[i][j + 1] >= L[i + 1][j])) {
      push(right, B[j++], "add");
    } else {
      push(left, A[i++], "del");
    }
  }
  return { left, right };
}
