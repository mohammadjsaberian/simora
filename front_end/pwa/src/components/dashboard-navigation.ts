import {
  Boxes,
  BrainCircuit,
  ChartNoAxesCombined,
  ClipboardCheck,
  Gauge,
  Package2,
  Settings,
  Sparkles,
  Tags
} from "lucide-react";
import type {MonthlySummary} from "@/features/business/state-types";

export const panelNavigationSections = [
  {key: "overview", items: [{key: "dashboard", href: "/dashboard", icon: Gauge}]},
  {key: "business", items: [
    {key: "businessOverview", href: "/overview", icon: Boxes},
    {key: "businessBehavior", href: "/behavior", icon: BrainCircuit},
    {key: "categories", href: "/categories", icon: Tags},
    {key: "products", href: "/products", icon: Package2}
  ]},
  {key: "updates", items: [{key: "monthlyCheckin", href: "/monthly-checkin", icon: ClipboardCheck}]},
  {key: "intelligence", items: [
    {key: "analytics", icon: ChartNoAxesCombined},
    {key: "simulation", icon: Sparkles}
  ]},
  {key: "settingsSection", items: [{key: "settings", href: "/settings", icon: Settings}]}
] as const;

export function monthlyUpdateNeedsAction(status?: MonthlySummary["status"]) {
  return status === "DUE" || status === "IN_PROGRESS" || status === "OVERDUE";
}
