import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query"

import { createUsage, listUsages } from "./api"

const usagesKey = ["usages"] as const

export function useUsages(subscriberId: string, page: number) {
  return useQuery({
    queryKey: [...usagesKey, subscriberId, page] as const,
    queryFn: ({ signal }) => listUsages(subscriberId, page, signal),
    placeholderData: (previous, query) =>
      query?.queryKey[1] === subscriberId ? previous : undefined,
    retry: false,
  })
}

export function useCreateUsage() {
  const queryClient = useQueryClient()

  return useMutation({
    mutationFn: createUsage,
    onSuccess: () => queryClient.invalidateQueries({ queryKey: usagesKey }),
  })
}
