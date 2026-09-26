export type BusinessKind = "RESTAURANT" | "CAFE" | "RETAIL" | "MANUFACTURING" | "OTHER";

export interface BusinessProfile {
  id: number;
  name: string;
  kind: BusinessKind;
  country?: string;
  currency: string;
  timezone: string;
  setupCompleted: boolean;
  createdAt: string;
  updatedAt: string;
}

export interface BusinessSetupInput {
  name: string;
  kind: BusinessKind;
  country: string;
  currency: string;
  timezone: string;
}
