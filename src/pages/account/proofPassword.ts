import { z } from 'zod'

import { requiredText } from '../../forms/requiredText.ts'

// proofPassword is the schema of the proof's password (ProofPasswordField): required of a User who
// has one, and nothing for a User with none.
export function proofPassword(passwordless: boolean) {
  return passwordless ? z.string() : requiredText
}
