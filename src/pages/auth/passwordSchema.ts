import * as z from 'zod'

// A blank password must stay in the form. Verification without a password asks the server
// whether this browser needs the password form in the first place.
export function passwordSchema(mismatch: string) {
  return z
    .object({ password: z.string().min(1), confirm: z.string() })
    .refine(({ password, confirm }) => password === confirm, {
      path: ['confirm'],
      message: mismatch,
    })
}
