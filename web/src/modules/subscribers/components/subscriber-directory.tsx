import type { UseQueryResult } from "@tanstack/react-query"
import { ArrowUpRight } from "lucide-react"
import { Link } from "react-router"

import { ListError } from "@/components/list-error"
import { ListState } from "@/components/list-state"
import { Pagination } from "@/components/pagination"
import { Panel } from "@/components/panel"
import { RecordsTable, SubscriberId } from "@/components/records-table"
import { Button } from "@/components/ui/button"
import {
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table"
import { dateFormat } from "@/lib/format"
import type { PageResponse } from "@/lib/pagination"

import type { Subscriber } from "../api"

function SubscriberTable({ items }: { items: Subscriber[] }) {
  return (
    <RecordsTable
      className="[&_th:first-child]:rounded-tl-xl [&_th:last-child]:rounded-tr-xl"
      aria-label="Subscribers"
    >
      <TableHeader>
        <TableRow>
          <TableHead scope="col">Subscriber ID</TableHead>
          <TableHead scope="col">Name</TableHead>
          <TableHead scope="col">Plan</TableHead>
          <TableHead scope="col">Activation date</TableHead>
          <TableHead scope="col">
            <span className="sr-only">Usage</span>
          </TableHead>
        </TableRow>
      </TableHeader>
      <TableBody>
        {items.map((subscriber) => (
          <TableRow key={subscriber.id}>
            <TableCell>
              <SubscriberId>{subscriber.id}</SubscriberId>
            </TableCell>
            <TableCell className="font-[610]">{subscriber.name}</TableCell>
            <TableCell>
              <span className="inline-block rounded-md bg-muted px-[0.55rem] py-[0.15rem] text-[0.75rem] font-[540] text-foreground">
                {subscriber.plan}
              </span>
            </TableCell>
            <TableCell>
              <time dateTime={subscriber.activationDate}>
                {dateFormat.format(new Date(subscriber.activationDate))}
              </time>
            </TableCell>
            <TableCell className="text-right">
              <Link
                className="inline-flex items-center gap-1 font-[580] text-primary underline underline-offset-[0.19em] hover:decoration-2"
                to={`/usages?${new URLSearchParams({ subscriberId: subscriber.id })}`}
                aria-label={`View usage for ${subscriber.id}`}
              >
                View usage <ArrowUpRight size={15} aria-hidden="true" />
              </Link>
            </TableCell>
          </TableRow>
        ))}
      </TableBody>
    </RecordsTable>
  )
}

export function SubscriberDirectory({
  result,
  page,
  onPageChange,
}: {
  result: UseQueryResult<PageResponse<Subscriber>>
  page: number
  onPageChange: (page: number) => void
}) {
  return (
    <Panel aria-label="Subscriber directory">
      <div className="flex justify-end px-panel-gutter py-4">
        <Button
          type="button"
          variant="outline"
          size="lg"
          aria-label="Reload subscribers"
          disabled={result.isFetching}
          onClick={() => void result.refetch({ cancelRefetch: false })}
        >
          Reload
        </Button>
      </div>
      {result.isError && (
        <ListError
          title="Couldn’t load subscribers"
          error={result.error}
          retry={() => void result.refetch()}
        />
      )}
      <div aria-busy={result.isFetching}>
        {result.isPending && (
          <ListState loading>Loading subscribers…</ListState>
        )}
        {result.data && (
          <>
            {result.data.items.length > 0 ? (
              <SubscriberTable items={result.data.items} />
            ) : (
              <ListState>
                <p>
                  {page > 1
                    ? "No subscribers on this page."
                    : "No subscribers yet."}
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
              itemName={result.data.total === 1 ? "subscriber" : "subscribers"}
              pending={result.isPlaceholderData}
              onChange={onPageChange}
            />
          </>
        )}
      </div>
    </Panel>
  )
}
