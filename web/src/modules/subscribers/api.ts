import { requestJSON } from "@/lib/http"
import type { PageResponse } from "@/lib/pagination"

export type Subscriber = {
  id: string
  name: string
  plan: string
  activationDate: string
}

export function listSubscribers(page: number, signal: AbortSignal) {
  return requestJSON<PageResponse<Subscriber>>(`/subscribers?page=${page}`, {
    signal,
  })
}
