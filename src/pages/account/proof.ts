import type { SiteSecondFactorStartInput } from '../../generated/site/types.gen.ts'

// The proof a step that changes how the User signs in carries (ADR 0052, ADR 0176): the password,
// or nothing for a User who has none (the server then reads the fresh proof from the session).
export type Proof = SiteSecondFactorStartInput

export const proofOf = (passwordless: boolean, currentPassword: string): Proof =>
  passwordless ? {} : { currentPassword }
