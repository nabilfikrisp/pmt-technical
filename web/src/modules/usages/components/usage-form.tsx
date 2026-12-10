import { zodResolver } from "@hookform/resolvers/zod"
import { CircleAlert, CircleCheck, Plus } from "lucide-react"
import { useRef, type SubmitEvent } from "react"
import { useForm } from "react-hook-form"

import { Panel } from "@/components/panel"
import { Alert, AlertDescription, AlertTitle } from "@/components/ui/alert"
import { Button } from "@/components/ui/button"
import { Field, FieldError, FieldLabel } from "@/components/ui/field"
import { Input } from "@/components/ui/input"

import { useCreateUsage } from "../queries"
import {
  recordUsageSchema,
  type CreateUsage,
  type UsageFormValues,
} from "../schema"

const counters = [
  { name: "callMinutes", label: "Call minutes" },
  { name: "smsCount", label: "SMS count" },
  { name: "dataUsageMB", label: "Data usage (MB)" },
] as const

const defaults: UsageFormValues = {
  subscriberId: "",
  callMinutes: "0",
  smsCount: "0",
  dataUsageMB: "0",
}

const fieldClass = "gap-[0.4rem]"
const inputClass = "h-10 caret-primary tabular-nums read-only:bg-input/50"

export function UsageForm() {
  const mutation = useCreateUsage()
  const saveInFlight = useRef(false)
  const {
    register,
    handleSubmit,
    reset,
    formState: { errors },
  } = useForm<UsageFormValues, unknown, CreateUsage>({
    resolver: zodResolver(recordUsageSchema),
    defaultValues: defaults,
  })

  const save = handleSubmit(
    async (record) => {
      const saved = await mutation.mutateAsync(record).catch(() => undefined)
      if (saved) reset({ ...defaults, subscriberId: saved.subscriberId })
    },
    () => mutation.reset()
  )

  async function submit(event: SubmitEvent<HTMLFormElement>) {
    if (saveInFlight.current) {
      event.preventDefault()
      return
    }

    saveInFlight.current = true
    try {
      await save(event)
    } finally {
      saveInFlight.current = false
    }
  }

  return (
    <Panel
      id="record-usage"
      className="px-panel-gutter py-5"
      aria-labelledby="entry-heading"
      tabIndex={-1}
    >
      <div className="mb-5">
        <h2
          id="entry-heading"
          className="text-[1.125rem] font-[650] tracking-tight"
        >
          Record usage
        </h2>
        <p className="mt-1 text-[0.875rem] text-muted-foreground">
          Enter the counters for one subscriber.
        </p>
      </div>
      <form onSubmit={submit} noValidate>
        <fieldset className="grid min-w-0 gap-3.5">
          <legend className="sr-only">Usage details</legend>
          <Field className={fieldClass} data-invalid={!!errors.subscriberId}>
            <FieldLabel htmlFor="record-subscriber-id">
              Subscriber ID
            </FieldLabel>
            <Input
              className={inputClass}
              id="record-subscriber-id"
              placeholder="e.g. SUB01"
              autoComplete="off"
              spellCheck={false}
              required
              readOnly={mutation.isPending}
              aria-invalid={!!errors.subscriberId}
              aria-describedby={
                errors.subscriberId ? "record-subscriber-id-error" : undefined
              }
              {...register("subscriberId")}
            />
            <FieldError
              id="record-subscriber-id-error"
              errors={[errors.subscriberId]}
            />
          </Field>
          {counters.map(({ name, label }) => {
            const id = `record-${name}`
            return (
              <Field
                className={fieldClass}
                key={name}
                data-invalid={!!errors[name]}
              >
                <FieldLabel htmlFor={id}>{label}</FieldLabel>
                <Input
                  className={inputClass}
                  id={id}
                  inputMode="numeric"
                  required
                  readOnly={mutation.isPending}
                  aria-invalid={!!errors[name]}
                  aria-describedby={errors[name] ? `${id}-error` : undefined}
                  {...register(name)}
                />
                <FieldError id={`${id}-error`} errors={[errors[name]]} />
              </Field>
            )
          })}
          <Button
            className="mt-1 h-10 w-full hover:bg-primary-hover"
            type="submit"
            aria-disabled={mutation.isPending}
          >
            <Plus aria-hidden="true" />
            {mutation.isPending ? "Saving…" : "Save usage"}
          </Button>
        </fieldset>
      </form>
      {mutation.isSuccess && (
        <p
          className="mt-3.5 flex items-start gap-2 rounded-lg bg-secondary p-[0.65rem] text-[0.8125rem] wrap-anywhere text-secondary-foreground"
          role="status"
        >
          <CircleCheck
            aria-hidden="true"
            className="mt-0.5 shrink-0"
            size={17}
          />
          <span>
            Usage saved for <strong>{mutation.data.subscriberId}</strong>.
          </span>
        </p>
      )}
      {mutation.isError && (
        <Alert className="mt-3.5" variant="destructive">
          <CircleAlert aria-hidden="true" />
          <AlertTitle>Couldn’t save usage</AlertTitle>
          <AlertDescription>{mutation.error.message}</AlertDescription>
        </Alert>
      )}
    </Panel>
  )
}
