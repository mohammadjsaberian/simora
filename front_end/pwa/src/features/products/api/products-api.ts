import {apiRequest} from "@/services/api-client";
import type {Product, ProductInput} from "../types/product";

export const productsApi = {
  list: () => apiRequest<Product[]>("/products"),
  get: (id: number) => apiRequest<Product>(`/products/${id}`),
  create: (input: ProductInput) => apiRequest<Product>("/products", {method: "POST", body: JSON.stringify(input)}),
  update: (id: number, input: ProductInput) => apiRequest<Product>(`/products/${id}`, {method: "PUT", body: JSON.stringify(input)}),
  delete: (id: number) => apiRequest<Record<string, never>>(`/products/${id}`, {method: "DELETE"})
};
