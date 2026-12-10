import { keepPreviousData, useQuery } from "@tanstack/react-query"

import { listSubscribers } from "./api"

export function useSubscribers(page: number) {
  return useQuery({
    queryKey: ["subscribers", page],
    queryFn: ({ signal }) => listSubscribers(page, signal),
    placeholderData: keepPreviousData,
    retry: false,
  })
}
