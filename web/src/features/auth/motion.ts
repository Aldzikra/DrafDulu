/** Getar horizontal singkat untuk form yang ditolak. Dilewati bila pengguna minta reduced-motion. */
export function shake(el: HTMLElement | null) {
  if (!el || matchMedia("(prefers-reduced-motion: reduce)").matches) return;
  el.animate(
    [
      { transform: "translateX(0)" },
      { transform: "translateX(-8px)" },
      { transform: "translateX(6px)" },
      { transform: "translateX(-4px)" },
      { transform: "translateX(2px)" },
      { transform: "translateX(0)" },
    ],
    { duration: 360, easing: "cubic-bezier(.2,.8,.2,1)" },
  );
}
