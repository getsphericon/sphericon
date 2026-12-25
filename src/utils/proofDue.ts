import type { SiteSecondFactorStatus } from '../generated/site-orval/models.ts'

// Where the User stands for a proof, as every list of the security page reports it.
export type ProofStanding = Pick<SiteSecondFactorStatus, 'passwordSet' | 'identityProofFresh'>

// Whether the User owes a fresh proof before the step: they have no password to type and their
// session holds no proof that stands in for one.
export function proofDue(standing: ProofStanding) {
  return !standing.passwordSet && !standing.identityProofFresh
}
