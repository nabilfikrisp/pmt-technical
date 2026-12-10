import { Link, Navigate, Route, Routes } from "react-router"

import { PageHeading } from "@/components/page-heading"
import { SubscribersPage } from "@/modules/subscribers/page"
import { UsagesPage } from "@/modules/usages/page"

import { AppLayout } from "./layout"

export function AppRoutes() {
  return (
    <AppLayout>
      <Routes>
        <Route path="/" element={<Navigate replace to="/usages" />} />
        <Route path="/usages" element={<UsagesPage />} />
        <Route path="/subscribers" element={<SubscribersPage />} />
        <Route
          path="*"
          element={
            <PageHeading
              title="Page not found"
              action={
                <Link
                  className="font-[580] text-primary underline underline-offset-[0.19em] hover:decoration-2"
                  to="/usages"
                >
                  Go to usage
                </Link>
              }
            />
          }
        />
      </Routes>
    </AppLayout>
  )
}
