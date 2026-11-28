import { AuthShell } from "@/features/auth/components/AuthShell";

// Layout bersama /login & /register: panel samping tetap terpasang saat berpindah halaman.
export default function AuthLayout({ children }: { children: React.ReactNode }) {
  return <AuthShell>{children}</AuthShell>;
}
