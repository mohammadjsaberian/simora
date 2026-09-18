import {useMutation, useQuery, useQueryClient} from "@tanstack/react-query";
import {businessApi} from "./api";

export const businessProfileKey = ["business-profile"] as const;

export function useBusinessProfile(enabled = true) {
  return useQuery({
    queryKey: businessProfileKey,
    queryFn: businessApi.profile,
    retry: false,
    enabled
  });
}

export function useCompleteBusinessSetup() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: businessApi.completeSetup,
    onSuccess: (profile) => queryClient.setQueryData(businessProfileKey, profile)
  });
}
