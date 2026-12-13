import type * as z from 'zod'

// chosen is the schema of a form's field that a picker fills (a Select, a file input): null while
// nothing is chosen, which the contract's schema of the value does not take, so the form's values
// can start empty (ADR 0206: a reference not chosen is null). Submit refuses null as missing, with
// the message of every required value (src/i18n.ts), and the value as the contract has it passes.
export function chosen<TSchema extends z.ZodType>(schema: TSchema) {
  return schema.nullable().refine((value) => value !== null)
}
