import type { z } from 'zod'

// proofPassword is the contract's proof password (`currentPassword`) as a form checks it. A User
// with a password must type one: a blank proof reaches ProvePassword as a wrong password and
// counts on the login throttle (internal/domain/identity/login/prove.go). A User with none proves
// it another way and leaves it blank (ProofPasswordField).
export function proofPassword(
  field: z.ZodString | z.ZodExactOptional<z.ZodString>,
  passwordless: boolean,
) {
  const password = 'unwrap' in field ? field.unwrap() : field
  return passwordless ? password : password.min(1)
}
