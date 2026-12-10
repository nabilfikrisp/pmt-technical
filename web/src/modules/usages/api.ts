import { requestJSON } from "@/lib/http"
import type { PageResponse } from "@/lib/pagination"

import type { CreateUsage } from "./schema"

export type Usage = {
  subscriberId: string
  callMinutes: number | bigint
  smsCount: number | bigint
  dataUsageMB: number | bigint
  timestamp: string
}

export function listUsages(
  subscriberId: string,
  page: number,
  signal: AbortSignal
) {
  const params = new URLSearchParams({ page: String(page) })
  if (subscriberId) params.set("subscriberId", subscriberId)

  return requestJSON<PageResponse<Usage>>(`/usages?${params}`, { signal })
}

export function createUsage(record: CreateUsage) {
  return requestJSON<Usage>("/usages", { json: record })
}
