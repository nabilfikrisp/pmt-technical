import type { ComponentProps, ReactNode } from "react"

import { Table } from "@/components/ui/table"
import { cn } from "@/lib/utils"

export function RecordsTable({
  className,
  ...props
}: ComponentProps<typeof Table>) {
  return (
    <Table
      className={cn(
        "tabular-nums [&_td]:h-13.5 [&_th]:h-10.5 [&_th]:bg-muted [&_th]:text-[0.75rem] [&_th]:font-[610] [&_th]:text-muted-foreground",
        "[&_td]:px-table-gutter [&_td:first-child]:pl-panel-gutter [&_td:last-child]:pr-panel-gutter [&_th]:px-table-gutter [&_th:first-child]:pl-panel-gutter [&_th:last-child]:pr-panel-gutter",
        className
      )}
      {...props}
    />
  )
}

export function SubscriberId({ children }: { children: ReactNode }) {
  return (
    <span className="inline-block text-[0.8125rem] font-[650] tracking-[0.02em] text-secondary-foreground">
      {children}
    </span>
  )
}
