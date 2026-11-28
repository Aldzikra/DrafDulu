import Link from "next/link";
import {
  Check,
  Columns2,
  FileText,
  FlaskConical,
  GraduationCap,
  List,
  Megaphone,
  MessageCircle,
  Pencil,
  Presentation,
  Users,
  type LucideIcon,
} from "lucide-react";
import { Brand } from "@/shared/ui/Brand";
import { ChatExamples } from "./ChatExamples";
import { MarketingNav } from "./MarketingNav";
import { ProductPreview } from "./ProductPreview";
import { RevealOnScroll } from "./RevealOnScroll";

type Use = { icon: LucideIcon; title: string; desc: string; ex: string };

const MODES: Use[] = [
  { icon: GraduationCap, title: "Mode Dosen", desc: "Sopan dan profesional: salam, perkenalan dengan NIM, maksud yang jelas, dan penutup.", ex: "“pak mau bimbingan bab 3”" },
  { icon: Users, title: "Mode Mahasiswa", desc: "Santai tapi jelas untuk teman dan grup kelompok, poin penting nggak tenggelam.", ex: "“bagi tugas makalah kelompok”" },
  { icon: Megaphone, title: "Mode Pengumuman", desc: "Broadcast kelas yang ringkas: apa, kapan, di mana, dan apa yang harus dilakukan.", ex: "“kuis pindah ke kamis jam 10”" },
  { icon: Pencil, title: "Mode Perbaiki", desc: "Tempel pesan yang sudah kamu tulis, DrafDulu rapikan ejaan, struktur, dan nadanya.", ex: "“maaf pak telat ngumpulin tugas”" },
];

// Fitur akademik = "Segera hadir" (bukan fitur aktif). Jangan tautkan ke halaman apa pun.
const SOON: Use[] = [
  { icon: List, title: "Ringkasan Materi", desc: "Ubah catatan kuliah yang berantakan jadi poin-poin yang mudah diulang.", ex: "“rangkum materi stack & queue”" },
  { icon: FileText, title: "Esai & Makalah", desc: "Dapatkan kerangka pendahuluan, isi, dan penutup untuk kamu kembangkan sendiri.", ex: "“esai media sosial dan cara belajar”" },
  { icon: Presentation, title: "Catatan Presentasi", desc: "Pecah topik jadi alur bicara per slide, lengkap dengan pembagian waktu.", ex: "“presentasi energi terbarukan 5 menit”" },
  { icon: FlaskConical, title: "Laporan Praktikum", desc: "Susun tujuan, alat dan bahan, langkah kerja, dan tempat untuk data hasilmu.", ex: "“laporan praktikum bandul sederhana”" },
  { icon: MessageCircle, title: "Pertanyaan Diskusi", desc: "Siapkan pertanyaan yang tajam untuk kelas, seminar, atau kelompok belajar.", ex: "“pertanyaan diskusi etika profesi”" },
  { icon: Columns2, title: "Bandingkan versi", desc: "Lihat beda v1 dan v2 berdampingan, lalu tandai versi final.", ex: "Canvas v1 ↔ v2" },
];

const STEPS = [
  { title: "Pilih mode", desc: "Dosen, Mahasiswa, Pengumuman, atau Perbaiki." },
  { title: "Tulis seadanya", desc: "Ketik maksudmu apa adanya." },
  { title: "Salin & kirim", desc: "Minta lebih singkat atau lebih panjang kalau perlu, lalu salin ke chat." },
];

const INTEGRITY = [
  "Info yang belum kamu berikan ditandai [placeholder], tidak dikarang.",
  "Tidak membantu membuat alasan atau surat palsu.",
  "Teks yang kamu tulis tidak disimpan di server.",
];

function UseCard({ u, soon }: { u: Use; soon?: boolean }) {
  const Icon = u.icon;
  return (
    <article className={`use reveal${soon ? " soon" : ""}`}>
      <span className="use-ic">
        <Icon size={20} aria-hidden />
      </span>
      <h3>{u.title}</h3>
      <p>{u.desc}</p>
      <code>{u.ex}</code>
    </article>
  );
}

export function LandingPage() {
  return (
    <div className="site">
      <MarketingNav />
      <main>
        <section className="hero">
          <div className="container hero-grid">
            <div>
              <span className="eyebrow">Asisten chat untuk mahasiswa</span>
              <h1>
                Tulis seadanya.
                <br />
                DrafDulu, baru kirim.
              </h1>
              <p className="lead">
                Bingung nge-chat dosen? Ketik maksudmu apa adanya, pilih untuk siapa pesannya, dan DrafDulu menyusunnya
                jadi pesan yang sopan, jelas, dan pas nadanya.
              </p>
              <div className="hero-cta">
                <Link className="btn btn-ink btn-lg" href="/workspace">
                  Coba sekarang, gratis
                </Link>
                <a className="btn btn-lg" href="#contoh">
                  Lihat contoh chat
                </a>
              </div>
              <p className="hero-note">
                Bisa dicoba tanpa akun.{" "}
                <Link href="/register" className="link">
                  Daftar
                </Link>{" "}
                untuk menyimpan profil dan NIM. Teks pesanmu tidak disimpan.
              </p>
            </div>
            <ProductPreview />
          </div>
        </section>

        <section className="section" id="fitur">
          <div className="container">
            <div className="section-head reveal">
              <h2>Satu pesan, empat nada yang pas</h2>
              <p>Pilih mode sesuai lawan bicaramu. Aturan sopan santun kampus sudah tertanam, jadi kamu tinggal salin.</p>
            </div>
            <div className="uses uses-4">
              {MODES.map((u) => (
                <UseCard key={u.title} u={u} />
              ))}
            </div>
          </div>
        </section>

        <section className="section" id="contoh" style={{ paddingTop: 24 }}>
          <div className="container">
            <div className="section-head reveal">
              <h2>Sebelum dan sesudah DrafDulu</h2>
              <p>Contoh nyata dari pesan yang sering bikin ragu.</p>
            </div>
            <ChatExamples />
          </div>
        </section>

        <section className="section" id="cara" style={{ paddingTop: 24 }}>
          <div className="container">
            <div className="section-head reveal">
              <h2>Tiga langkah, tanpa ribet</h2>
            </div>
            <div className="steps">
              {STEPS.map((s) => (
                <div className="step reveal" key={s.title}>
                  <h3>{s.title}</h3>
                  <p>{s.desc}</p>
                </div>
              ))}
            </div>
          </div>
        </section>

        <section className="section" id="integritas" style={{ paddingTop: 24 }}>
          <div className="container">
            <div className="integrity reveal">
              <div>
                <h2 style={{ fontSize: "clamp(26px, 3vw, 34px)", lineHeight: 1.15, marginBottom: 12 }}>Sopan, bukan palsu</h2>
                <p style={{ color: "var(--text-2)" }}>DrafDulu merapikan cara kamu menyampaikan, bukan mengarang isi pesanmu.</p>
              </div>
              <ul>
                {INTEGRITY.map((t) => (
                  <li key={t}>
                    <Check size={18} style={{ color: "var(--teal-text)", flexShrink: 0, marginTop: 3 }} aria-hidden />
                    {t}
                  </li>
                ))}
              </ul>
            </div>
          </div>
        </section>

        <section className="section" id="berikutnya" style={{ paddingTop: 24 }}>
          <div className="container">
            <div className="section-head reveal">
              <span className="eyebrow" style={{ marginBottom: 14 }}>
                Segera hadir
              </span>
              <h2>Berikutnya: draf tugas sekolah &amp; kuliah</h2>
              <p>Setelah chat, DrafDulu akan membantu menyusun draf akademik. Masih dalam pengembangan.</p>
            </div>
            <div className="uses">
              {SOON.map((u) => (
                <UseCard key={u.title} u={u} soon />
              ))}
            </div>
          </div>
        </section>

        <section className="section" style={{ paddingTop: 24 }}>
          <div className="container">
            <div className="cta reveal">
              <h2>Chat ke dosen nggak perlu deg-degan lagi</h2>
              <p>Gratis, tanpa akun.</p>
              <Link className="btn btn-lg" href="/workspace">
                Coba DrafDulu
              </Link>
            </div>
          </div>
        </section>
      </main>

      <footer className="footer">
        <div className="container footer-in">
          <Brand size={24} style={{ fontSize: 16, color: "var(--text)" }} />
          <span>© 2026 DrafDulu</span>
          <nav aria-label="Tautan kaki">
            <a href="#">Privasi</a>
            <a href="#">Ketentuan</a>
            <a href="#">Kontak</a>
          </nav>
        </div>
      </footer>
      <RevealOnScroll />
    </div>
  );
}
