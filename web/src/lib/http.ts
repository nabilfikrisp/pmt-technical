import { isInteger, parse, stringify } from "lossless-json"

function hasErrorMessage(body: unknown): body is { error: string } {
  return (
    body !== null &&
    typeof body === "object" &&
    "error" in body &&
    typeof body.error === "string"
  )
}

export async function requestJSON<T>(
  path: string,
  { signal, json }: { signal?: AbortSignal; json?: unknown } = {}
): Promise<T> {
  const response = await fetch(`/api${path}`, {
    signal,
    headers: {
      Accept: "application/json",
      ...(json !== undefined && { "Content-Type": "application/json" }),
    },
    ...(json !== undefined && { method: "POST", body: stringify(json) }),
  })

  if (!response.ok) {
    const body: unknown = await response.json().catch(() => null)
    if (hasErrorMessage(body)) {
      throw new Error(body.error)
    }
    throw new Error(`Request failed (HTTP ${response.status}).`)
  }

  return parse(await response.text(), null, {
    parseNumber(value) {
      const number = Number(value)
      const needsBigInt = isInteger(value) && !Number.isSafeInteger(number)
      if (needsBigInt) {
        return BigInt(value)
      }
      return number
    },
  }) as T
}
