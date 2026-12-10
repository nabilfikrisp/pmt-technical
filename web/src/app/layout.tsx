import { Radio } from "lucide-react"
import type { ReactNode } from "react"
import { Link, NavLink } from "react-router"

const pageWidth = "mx-auto w-full max-w-[86rem] px-page-gutter"

const navLink =
  "relative grid place-items-center px-0.5 text-[0.875rem] font-[520] text-muted-foreground after:absolute after:inset-x-0 after:bottom-0 after:h-0.5 after:rounded-t-[2px] hover:text-primary aria-[current=page]:text-primary aria-[current=page]:after:bg-primary"

function SiteHeader() {
  return (
    <header className="border-b bg-card">
      <div
        className={`${pageWidth} flex min-h-16 items-center gap-[clamp(1.5rem,4.25vw,4.25rem)] compact:min-h-14 compact:justify-between compact:gap-3`}
      >
        <Link
          className="inline-flex items-center gap-2.5 font-[620] tracking-tight whitespace-nowrap"
          to="/"
          aria-label="Usage Tracker home"
        >
          <span className="grid size-9 place-items-center rounded-[0.65rem] bg-primary text-primary-foreground">
            <Radio size={20} aria-hidden="true" />
          </span>
          <span>Usage Tracker</span>
        </Link>
        <nav
          className="flex gap-6 self-stretch compact:gap-3"
          aria-label="Main"
        >
          <NavLink className={navLink} to="/usages">
            Usage
          </NavLink>
          <NavLink className={navLink} to="/subscribers">
            Subscribers
          </NavLink>
        </nav>
      </div>
    </header>
  )
}

export function AppLayout({ children }: { children: ReactNode }) {
  return (
    <>
      <a
        className="absolute top-3 left-4 z-10 -translate-y-[200%] rounded-lg bg-primary px-3 py-2 text-primary-foreground focus:translate-y-0"
        href="#main-content"
      >
        Skip to content
      </a>
      <SiteHeader />
      <main
        className={`${pageWidth} py-[clamp(1.75rem,5vw,3.75rem)] focus:outline-none`}
        id="main-content"
        tabIndex={-1}
      >
        {children}
      </main>
    </>
  )
}
