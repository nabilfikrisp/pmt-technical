import { useRef, useState, type SubmitEvent } from "react"

import { Button } from "@/components/ui/button"
import { FieldError, FieldLabel } from "@/components/ui/field"
import { Input } from "@/components/ui/input"

import { subscriberId } from "../schema"

export function UsageFilter({
  applied,
  onApply,
}: {
  applied: string
  onApply: (value: string) => void
}) {
  const input = useRef<HTMLInputElement>(null)
  const [draft, setDraft] = useState({ applied, value: applied, error: "" })

  if (draft.applied !== applied) {
    setDraft({ applied, value: applied, error: "" })
  }

  function submit(event: SubmitEvent<HTMLFormElement>) {
    event.preventDefault()
    const result = subscriberId.safeParse(draft.value)
    if (!result.success) {
      setDraft({
        ...draft,
        error:
          result.error.issues[0]?.message ?? "Enter a valid subscriber ID.",
      })
      return
    }
    setDraft({ ...draft, value: result.data, error: "" })
    onApply(result.data)
  }

  function clear() {
    input.current?.focus()
    onApply("")
  }

  const { value, error } = draft

  return (
    <form className="max-w-full" onSubmit={submit}>
      <div className="flex flex-wrap items-end sm:justify-end gap-2">
        <div className="flex w-[min(100%,11rem)] flex-col gap-[0.4rem]">
          <FieldLabel
            className="text-[0.75rem] leading-snug text-muted-foreground"
            htmlFor="filter-subscriber-id"
          >
            Filter by subscriber ID
          </FieldLabel>
          <Input
            className="h-9"
            ref={input}
            id="filter-subscriber-id"
            placeholder="All subscribers"
            value={value}
            autoComplete="off"
            spellCheck={false}
            aria-invalid={!!error}
            aria-describedby={error ? "filter-subscriber-id-error" : undefined}
            onChange={(event) =>
              setDraft({ ...draft, value: event.target.value, error: "" })
            }
          />
        </div>
        <Button className="h-9" type="submit" variant="outline">
          Apply filter
        </Button>
        {applied && (
          <Button className="h-9" type="button" variant="ghost" onClick={clear}>
            Clear
          </Button>
        )}
      </div>
      {error && (
        <FieldError className="mt-[0.4rem]" id="filter-subscriber-id-error">
          {error}
        </FieldError>
      )}
    </form>
  )
}
