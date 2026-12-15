import type { ValidationResult } from 'react-querybuilder'

import { isRefusal, refusalsUnder } from '../../forms/refusals.ts'
import type { Refusal } from '../../forms/refusals.ts'

// ruleErrors is the form's errors of one rule, as its value editor shows them. The builder hands
// them to the editor as the reasons of the rule's validation, each at its path below the rule's
// leaf. `inputs` names the parts the editor has an input for: `at` is the error of one, `under` the
// errors below one that has a builder of its own (a filter), and `rest` the first error of any other
// part, which the editor shows beside its inputs so that none is lost.
export function ruleErrors(
  validation: boolean | ValidationResult | null | undefined,
  inputs: readonly string[] = [],
): {
  at: (input: string) => string | undefined
  under: (input: string) => readonly Refusal[]
  rest: string | undefined
} {
  const reasons: readonly unknown[] =
    typeof validation === 'object' && validation !== null ? (validation.reasons ?? []) : []
  const refusals = reasons.filter((reason) => isRefusal(reason))
  return {
    at: (input) => refusalsUnder(refusals, input)[0]?.message,
    under: (input) => refusalsUnder(refusals, input),
    rest: refusals.find((refusal) =>
      inputs.every((input) => refusalsUnder([refusal], input).length === 0),
    )?.message,
  }
}
