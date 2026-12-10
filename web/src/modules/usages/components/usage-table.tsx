import { RecordsTable, SubscriberId } from "@/components/records-table"
import {
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table"
import { dateFormat, numberFormat, timeFormat } from "@/lib/format"
import { cn } from "@/lib/utils"

import type { Usage } from "../api"

function RecordedAt({
  className,
  value,
  showZone = false,
}: {
  className?: string
  value: string
  showZone?: boolean
}) {
  const timestamp = new Date(value)
  return (
    <time className={className} dateTime={value}>
      {dateFormat.format(timestamp)}
      <span
        className={cn(
          "block text-muted-foreground",
          !showZone && "text-[0.75rem]"
        )}
      >
        {timeFormat.format(timestamp)}
        {showZone && " UTC"}
      </span>
    </time>
  )
}

export function UsageTable({ items }: { items: Usage[] }) {
  return (
    <RecordsTable
      className="compact:table-fixed compact:[&_td]:py-[0.65rem] compact:[&_td]:wrap-anywhere compact:[&_td]:whitespace-normal [&_th]:border-t compact:[&_th]:wrap-anywhere compact:[&_th]:whitespace-normal compact:[&_th:first-child]:w-[35%]"
      aria-label="Recorded usage"
    >
      <TableHeader>
        <TableRow>
          <TableHead scope="col">Subscriber ID</TableHead>
          <TableHead scope="col" className="text-right">
            Call min
          </TableHead>
          <TableHead scope="col" className="text-right">
            SMS
          </TableHead>
          <TableHead scope="col" className="text-right">
            Data (MB)
          </TableHead>
          <TableHead scope="col" className="text-right compact:hidden">
            Recorded (UTC)
          </TableHead>
        </TableRow>
      </TableHeader>
      <TableBody>
        {items.map((record, index) => (
          <TableRow key={`${record.subscriberId}-${record.timestamp}-${index}`}>
            <TableCell>
              <SubscriberId>{record.subscriberId}</SubscriberId>
              <RecordedAt
                className="mt-0.5 hidden text-[0.6875rem] text-muted-foreground compact:block"
                value={record.timestamp}
                showZone
              />
            </TableCell>
            <TableCell className="text-right">
              {numberFormat.format(record.callMinutes)}
            </TableCell>
            <TableCell className="text-right">
              {numberFormat.format(record.smsCount)}
            </TableCell>
            <TableCell className="text-right">
              {numberFormat.format(record.dataUsageMB)}
            </TableCell>
            <TableCell className="text-right compact:hidden">
              <RecordedAt value={record.timestamp} />
            </TableCell>
          </TableRow>
        ))}
      </TableBody>
    </RecordsTable>
  )
}
