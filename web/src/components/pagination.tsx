import { ChevronLeft, ChevronRight } from "lucide-react"

import { Button } from "@/components/ui/button"
import { numberFormat } from "@/lib/format"
import type { PageResponse } from "@/lib/pagination"

type PaginationProps = {
  data: PageResponse<unknown>
  itemName: string
  pending: boolean
  onChange: (page: number) => void
}

const pageButtonClass =
  "min-h-8.5 bg-card aria-disabled:text-muted-foreground aria-disabled:hover:bg-card aria-disabled:hover:text-muted-foreground"

export function Pagination({
  data,
  itemName,
  pending,
  onChange,
}: PaginationProps) {
  const { page, limit, total, items } = data
  const previousUnavailable = pending || page <= 1
  const nextUnavailable = pending || page >= Math.ceil(total / limit)
  const start = (page - 1) * limit + 1
  const count = items.length
    ? `${numberFormat.format(start)}–${numberFormat.format(start + items.length - 1)} of ${numberFormat.format(total)}`
    : total > 0
      ? `0 shown of ${numberFormat.format(total)}`
      : "0"

  return (
    <div className="flex min-h-17 flex-wrap items-center justify-between gap-x-4 gap-y-[0.65rem] border-t px-panel-gutter py-[0.8rem]">
      <p
        className="text-[0.8125rem] text-muted-foreground tabular-nums"
        role="status"
      >
        {count} {itemName}
      </p>
      <nav className="flex gap-1.5" aria-label="Pagination">
        <Button
          variant="outline"
          className={pageButtonClass}
          aria-disabled={previousUnavailable}
          onClick={() => {
            if (!previousUnavailable) onChange(page - 1)
          }}
        >
          <ChevronLeft aria-hidden="true" />
          Previous
        </Button>
        <Button
          variant="outline"
          className={pageButtonClass}
          aria-disabled={nextUnavailable}
          onClick={() => {
            if (!nextUnavailable) onChange(page + 1)
          }}
        >
          Next
          <ChevronRight aria-hidden="true" />
        </Button>
      </nav>
    </div>
  )
}
