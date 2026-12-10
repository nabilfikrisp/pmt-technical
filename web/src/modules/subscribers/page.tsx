import { useSearchParams } from "react-router"

import { PageHeading } from "@/components/page-heading"
import { readPage } from "@/lib/pagination"

import { SubscriberDirectory } from "./components/subscriber-directory"
import { useSubscribers } from "./queries"

export function SubscribersPage() {
  const [params, setParams] = useSearchParams()
  const page = readPage(params)
  const query = useSubscribers(page)

  function changePage(next: number) {
    setParams(next > 1 ? { page: String(next) } : {})
  }

  return (
    <>
      <PageHeading
        title="Subscribers"
        description="Find a subscriber and open their usage records."
      />
      <SubscriberDirectory
        result={query}
        page={page}
        onPageChange={changePage}
      />
    </>
  )
}
