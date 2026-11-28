import type { Metadata } from "next";
import { RegisterForm } from "@/features/auth/components/RegisterForm";

export const metadata: Metadata = { title: "Daftar · DrafDulu" };

export default function RegisterPage() {
  return <RegisterForm />;
}
