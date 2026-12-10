import type { ReactNode } from "react"

export function ListState({
  children,
  loading = false,
}: {
  children: ReactNode
  loading?: boolean
}) {
  return (
    <div
      className="grid min-h-36 content-center justify-items-center gap-2 border-t p-6 text-center text-muted-foreground"
      role={loading ? "status" : undefined}
    >
      {children}
    </div>
  )
}
