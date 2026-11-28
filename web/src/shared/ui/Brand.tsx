import Link from "next/link";

/** Logo + wordmark. `inverse` untuk latar gelap (panel samping auth). */
export function Brand({ size = 30, inverse = false, style }: { size?: number; inverse?: boolean; style?: React.CSSProperties }) {
  return (
    <Link className="brand" href="/" aria-label="DrafDulu, beranda" style={style}>
      {/* eslint-disable-next-line @next/next/no-img-element */}
      <img src={inverse ? "/mark-inverse.svg" : "/mark.svg"} width={size} height={size} alt="" />
      <span>
        Draf<b>Dulu</b>
      </span>
    </Link>
  );
}
