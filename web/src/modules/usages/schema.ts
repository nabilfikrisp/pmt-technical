import { z } from "zod"

const maxCounter = 9_223_372_036_854_775_807n
const encoder = new TextEncoder()

const counter = z
  .string()
  .trim()
  .regex(/^\d+$/, "Enter a whole number of 0 or more.")
  .transform((value) => BigInt(value))
  .refine(
    (value) => value <= maxCounter,
    "Enter a number up to 9,223,372,036,854,775,807."
  )

export function normalizeSubscriberId(value: string) {
  return value.replace(/^[\p{White_Space}\uFEFF]+|\p{White_Space}+$/gu, "")
}

export const subscriberId = z
  .string()
  .transform(normalizeSubscriberId)
  .refine(
    (value) => !value.includes("\0"),
    "Subscriber ID cannot contain a null character."
  )

export const recordUsageSchema = z.object({
  subscriberId: subscriberId
    .refine((value) => value.length > 0, "Enter a subscriber ID.")
    .refine(
      (value) => encoder.encode(value).length <= 32,
      "Subscriber ID must be at most 32 bytes."
    ),
  callMinutes: counter,
  smsCount: counter,
  dataUsageMB: counter,
})

export type UsageFormValues = z.input<typeof recordUsageSchema>
export type CreateUsage = z.output<typeof recordUsageSchema>
