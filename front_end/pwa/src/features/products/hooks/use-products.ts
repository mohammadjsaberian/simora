import {useMutation, useQuery, useQueryClient} from "@tanstack/react-query";
import {productsApi} from "../api/products-api";
import type {ProductInput} from "../types/product";

const key = ["products"] as const;

export function useProducts() {
  return useQuery({queryKey: key, queryFn: productsApi.list});
}

export function useCreateProduct() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: productsApi.create,
    onSuccess: async () => queryClient.invalidateQueries({queryKey: key})
  });
}

export function useUpdateProduct() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: ({id, input}: {id: number; input: ProductInput}) => productsApi.update(id, input),
    onSuccess: async () => queryClient.invalidateQueries({queryKey: key})
  });
}

export function useDeleteProduct() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: productsApi.delete,
    onSuccess: async () => queryClient.invalidateQueries({queryKey: key})
  });
}
