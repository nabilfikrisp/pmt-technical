export type PageResponse<T> = {
  items: T[]
  page: number
  limit: number
  total: number
}

export function readPage(params: URLSearchParams) {
  const value = params.get("page")
  const page = Number(value)
  const isValidPage =
    value !== null &&
    /^\d+$/.test(value) &&
    Number.isSafeInteger(page) &&
    page > 0

  if (isValidPage) {
    return page
  }
  return 1
}
