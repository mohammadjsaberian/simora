import {useMutation, useQuery, useQueryClient} from "@tanstack/react-query";
import {categoriesApi} from "../api/categories-api";

export const categoryKey = ["categories"] as const;

export function useCategories() {
  return useQuery({queryKey: categoryKey, queryFn: categoriesApi.list});
}

function useInvalidateCategories() {
  const client = useQueryClient();
  return () => client.invalidateQueries({queryKey: categoryKey});
}

export function useCreateCategory() {
  const invalidate = useInvalidateCategories();
  return useMutation({mutationFn: categoriesApi.create, onSuccess: invalidate});
}

export function useUpdateCategory() {
  const invalidate = useInvalidateCategories();
  return useMutation({mutationFn: ({id, name}: {id: number; name: string}) => categoriesApi.update(id, name), onSuccess: invalidate});
}

export function useDeleteCategory() {
  const invalidate = useInvalidateCategories();
  return useMutation({mutationFn: categoriesApi.delete, onSuccess: invalidate});
}
