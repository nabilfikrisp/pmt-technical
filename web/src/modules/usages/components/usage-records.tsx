import type { UseQueryResult } from "@tanstack/react-query"

import { ListError } from "@/components/list-error"
import { ListState } from "@/components/list-state"
import { Pagination } from "@/components/pagination"
import { Panel } from "@/components/panel"
import { Button } from "@/components/ui/button"
import type { PageResponse } from "@/lib/pagination"

import type { Usage } from "../api"
import { UsageFilter } from "./usage-filter"
import { UsageTable } from "./usage-table"

type UsageRecordsProps = {
  result: UseQueryResult<PageResponse<Usage>>
  filter: string
  page: number
  onFilterChange: (filter: string) => void
  onPageChange: (page: number) => void
}

export function UsageRecords({
  result,
  filter,
  page,
  onFilterChange,
  onPageChange,
}: UsageRecordsProps) {
  return (
    <Panel aria-labelledby="records-heading">
      <div className="flex flex-wrap items-end justify-between gap-x-6 gap-y-3.5 px-panel-gutter py-5">
        <h2
          id="records-heading"
          className="pb-[0.45rem] text-[1.125rem] font-[650] tracking-tight compact:pb-0"
        >
          Usage records
        </h2>
        <div className="flex max-w-full min-w-0 flex-wrap items-end gap-2 sm:justify-end">
          <UsageFilter applied={filter} onApply={onFilterChange} />
          <Button
            type="button"
            variant="outline"
            size="lg"
            aria-label="Reload usage records"
            disabled={result.isFetching}
            onClick={() => void result.refetch({ cancelRefetch: false })}
          >
            Reload
          </Button>
        </div>
      </div>
      {result.isError && (
        <ListError
          title="Couldn’t load usage"
          error={result.error}
          retry={() => void result.refetch()}
        />
      )}
      <div aria-busy={result.isFetching}>
        {result.isPending && (
          <ListState loading>Loading usage records…</ListState>
        )}
        {result.data && (
          <>
            {result.data.items.length > 0 ? (
              <UsageTable items={result.data.items} />
            ) : (
              <ListState>
                <p>
                  {page > 1
                    ? "No records on this page."
                    : filter
                      ? "No usage for this subscriber."
                      : "No usage recorded yet."}
                </p>
                {page > 1 && (
                  <Button variant="link" onClick={() => onPageChange(1)}>
                    Go to first page
                  </Button>
                )}
              </ListState>
            )}
            <Pagination
              data={result.data}
              itemName={result.data.total === 1 ? "record" : "records"}
              pending={result.isPlaceholderData}
              onChange={onPageChange}
            />
          </>
        )}
      </div>
    </Panel>
  )
}
