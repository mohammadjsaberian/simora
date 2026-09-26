export type WorkspaceProfileState = "loading" | "missing" | "incomplete" | "complete" | "error";
export const postRegistrationRoute = "/setup" as const;

export function resolveWorkspaceRoute(authenticated: boolean, state: WorkspaceProfileState) {
  if (!authenticated) return "/login" as const;
  if (state === "missing" || state === "incomplete") return "/setup" as const;
  if (state === "complete") return "/dashboard" as const;
  return null;
}
