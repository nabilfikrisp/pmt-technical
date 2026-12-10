import { ArrowDown } from "lucide-react"
import type { ReactNode } from "react"

import { PageHeading } from "@/components/page-heading"

export function UsageLayout({ children }: { children: ReactNode }) {
  return (
    <>
      <PageHeading
        title="Subscriber usage"
        description="Browse what’s been recorded and log new usage."
        action={
          <a
            className="mt-3 inline-flex items-center gap-1 font-[580] text-primary underline underline-offset-[0.19em] hover:decoration-2 lg:hidden"
            href="#record-usage"
          >
            Record usage <ArrowDown size={16} aria-hidden="true" />
          </a>
        }
      />
      <div className="grid items-start gap-6 lg:grid-cols-[minmax(0,2.45fr)_minmax(17.25rem,1fr)]">
        {children}
      </div>
    </>
  )
}
