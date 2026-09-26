export type ProductStatus = "ACTIVE" | "INACTIVE";

export interface Product {
  id: number;
  businessId: number;
  categoryId: number;
  name: string;
  description?: string;
  unitPrice: number;
  unitCost: number;
  status: ProductStatus;
  createdAt: string;
  updatedAt: string;
}

export interface ProductInput {
  categoryId: number;
  name: string;
  description: string | null;
  unitPrice: number;
  unitCost: number;
  status: ProductStatus;
}
