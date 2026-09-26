import {apiRequest} from "@/services/api-client";
import type {Category} from "../types/category";

export const categoriesApi = {
  list: () => apiRequest<Category[]>("/categories"),
  create: (name: string) => apiRequest<Category>("/categories", {method: "POST", body: JSON.stringify({name})}),
  update: (id: number, name: string) => apiRequest<Category>(`/categories/${id}`, {method: "PUT", body: JSON.stringify({name})}),
  delete: (id: number) => apiRequest<Record<string, never>>(`/categories/${id}`, {method: "DELETE"})
};
