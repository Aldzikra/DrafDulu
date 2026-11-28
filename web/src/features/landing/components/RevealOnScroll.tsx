"use client";

import { useEffect } from "react";

/** Menambah kelas `in` ke setiap `.reveal` saat masuk viewport. Tidak merender apa pun. */
export function RevealOnScroll() {
  useEffect(() => {
    const els = document.querySelectorAll<HTMLElement>(".site .reveal");
    const io = new IntersectionObserver(
      (entries) =>
        entries.forEach((x) => {
          if (!x.isIntersecting) return;
          x.target.classList.add("in");
          io.unobserve(x.target);
        }),
      { threshold: 0.12 },
    );
    els.forEach((el, i) => {
      el.style.transitionDelay = `${(i % 3) * 60}ms`;
      io.observe(el);
    });
    return () => io.disconnect();
  }, []);
  return null;
}
