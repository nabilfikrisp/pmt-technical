import type { ReactNode } from "react"

export function PageHeading({
  title,
  description,
  action,
}: {
  title: string
  description?: string
  action?: ReactNode
}) {
  return (
    <div className="mb-[clamp(1.5rem,3vw,2rem)]">
      <h1 className="text-[clamp(2.05rem,4.7vw,3.25rem)] leading-[1.1] font-[650] tracking-[-0.04em]">
        {title}
      </h1>
      {description && (
        <p className="mt-[0.65rem] text-muted-foreground">{description}</p>
      )}
      {action}
    </div>
  )
}
