import type { Metadata } from "next";
import { AuthShell } from "@/features/auth/components/AuthShell";
import { RegisterForm } from "@/features/auth/components/RegisterForm";

export const metadata: Metadata = { title: "Daftar · DrafDulu" };

export default function RegisterPage() {
  return (
    <AuthShell
      title="Mulai menulis lebih rapi."
      desc="Satu akun untuk semua drafmu: ke dosen, teman, dan kelas."
      points={["Gratis untuk pelajar & mahasiswa", "Nama & NIM terisi otomatis", "Akses awal fitur draf akademik"]}
      note="Kamu bisa menghapus akun dan seluruh draf kapan saja."
    >
      <RegisterForm />
    </AuthShell>
  );
}
