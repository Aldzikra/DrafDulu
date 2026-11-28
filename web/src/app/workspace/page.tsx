import type { Metadata } from "next";
import { DraftWorkspace } from "@/features/draft/components/DraftWorkspace";

export const metadata: Metadata = { title: "Workspace · DrafDulu" };

export default function AppPage() {
  return <DraftWorkspace />;
}
