import { z } from 'zod'

// emailAddress is an address as the browser's email input accepts it (the HTML rule, zod's
// html5Email), which a SaveForm no longer checks natively (noValidate). It takes what the server
// takes and the contract's own email check refuses, such as a punycode domain
// (user@xn--e1afmkfd.xn--p1ai). Left blank, it shows "This field is required" (src/i18n.ts).
export const emailAddress = z.email({ pattern: z.regexes.html5Email })

// emailAddressOf is the address of a contract's field whose own check is only its length (a
// plain string, or an EmailAddress the form checks as the browser did): the HTML rule, and the
// field's limit.
export function emailAddressOf(field: { maxLength: number | null }) {
  return field.maxLength === null ? emailAddress : emailAddress.max(field.maxLength)
}

// withEmailRule keeps a contract's address check and adds the HTML rule on top, as the browser's
// email input did before the form's schema ran: an address passes both.
export function withEmailRule<T extends z.ZodType<string, string>>(field: T) {
  return field.and(emailAddress)
}
