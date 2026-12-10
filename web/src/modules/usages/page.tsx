import { useSearchParams } from "react-router"

import { readPage } from "@/lib/pagination"

import { UsageForm } from "./components/usage-form"
import { UsageLayout } from "./components/usage-layout"
import { UsageRecords } from "./components/usage-records"
import { useUsages } from "./queries"
import { normalizeSubscriberId } from "./schema"

export function UsagesPage() {
  const [params, setParams] = useSearchParams()
  const subscriberId = normalizeSubscriberId(params.get("subscriberId") ?? "")
  const page = readPage(params)
  const query = useUsages(subscriberId, page)

  function navigate(filter: string, page: number) {
    const next = new URLSearchParams()
    if (filter) next.set("subscriberId", filter)
    if (page > 1) next.set("page", String(page))
    if (next.toString() !== params.toString()) setParams(next)
  }

  return (
    <UsageLayout>
      <UsageRecords
        result={query}
        filter={subscriberId}
        page={page}
        onFilterChange={(id) => navigate(id, 1)}
        onPageChange={(next) => navigate(subscriberId, next)}
      />
      <UsageForm />
    </UsageLayout>
  )
}
