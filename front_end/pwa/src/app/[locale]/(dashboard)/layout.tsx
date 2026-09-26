import type {ReactNode} from "react";
import {DashboardShell} from "@/components/dashboard-shell";
import {WorkspaceGate} from "@/features/workspace/workspace-gate";

export default function AuthenticatedLayout({children}: {children: ReactNode}) {
  return <WorkspaceGate><DashboardShell>{children}</DashboardShell></WorkspaceGate>;
}
