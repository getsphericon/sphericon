import * as z from 'zod'

import type { parseSchema } from '../../../../forms/schemaForm.ts'

// The property of an OAuth account schema that identifies the account: the one of `x-identity`,
// else the only required one. The server offers OAuth for no schema without it.
export function accountProperty(schema: ReturnType<typeof parseSchema>) {
  const identity = z.object({ 'x-identity': z.array(z.string()).optional() }).safeParse(schema)
    .data?.['x-identity']
  const [name = ''] = identity?.length === 1 ? identity : (schema.required ?? [])
  return name
}
