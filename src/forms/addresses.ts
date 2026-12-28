import { compact } from 'es-toolkit'
import { z } from 'zod'

import { i18n } from '../i18n.ts'

// An invite form holds the addresses as typed in one box, which a text field can only hold as a
// string: the widget-shape exception to "no layer converts between the API and a form". The form's
// schema is the generated schema of the write with that one field read through its split, so the
// form's issues come out under the fields they name; the same split makes the body on send. The
// server trims and judges each address (ADR 0206, 0317).
const ADDRESS_SEPARATORS = /[\s,]+/

export const addressesOf = (typed: string) => compact(typed.split(ADDRESS_SEPARATORS))

// typedAddresses is the schema of that box over emails, the generated schema of the list. An issue
// of the split list about one address comes out at `emails[i]`, a name no field renders, so it would
// show nowhere: it is read back onto the field itself, naming the address by its position, the way a
// refused write's `emails[i]` lands on it. The list's own issues (none given, too many) are at the
// field already.
export function typedAddresses(emails: z.ZodType<string[]>) {
  return z.string().transform((typed, ctx) => {
    const parsed = emails.safeParse(addressesOf(typed))
    if (parsed.success) {
      return parsed.data
    }
    for (const issue of parsed.error.issues) {
      const [position] = issue.path
      ctx.addIssue({
        code: 'custom',
        message:
          typeof position === 'number'
            ? i18n.t(($) => $.settings.members.addressInvalid, {
                position: position + 1,
                reason: issue.message,
              })
            : issue.message,
      })
    }
    return z.NEVER
  })
}
