// The proof-of-work solver, a chunk of its own that a form loads when it is shown (ADR 0094).
import { solveChallenge as solve } from 'altcha-lib'
import { deriveKey } from 'altcha-lib/algorithms/web/sha'

import type { FormSignedChallenge } from './generated/forms/models.ts'

export async function solveChallenge({ parameters, signature }: FormSignedChallenge) {
  // ALTCHA types `data` as a record, which the contract's named object is only once copied.
  const data = { ...parameters.data }
  return solve({
    challenge: { signature, parameters: { ...parameters, data } },
    deriveKey,
  })
}
