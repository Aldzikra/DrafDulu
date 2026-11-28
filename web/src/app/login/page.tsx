import type { Metadata } from "next";
import { AuthShell } from "@/features/auth/components/AuthShell";
import { LoginForm } from "@/features/auth/components/LoginForm";

export const metadata: Metadata = { title: "Masuk · DrafDulu" };

export default function LoginPage() {
  return (
    <AuthShell
      title="Selamat datang kembali."
      desc="Profil, NIM, dan riwayat drafmu tersimpan di semua perangkat."
      points={["Riwayat draf tersinkron", "Preferensi gaya tulisan tersimpan", "Template chat favorit selalu siap"]}
      note="Tulis seadanya. DrafDulu, baru kirim."
    >
      <LoginForm />
    </AuthShell>
  );
}
