import type { SiteWorkspaceResource } from '../generated/site-orval/models.ts'

// Where the signed-in User stands under a Workspace's Two-factor requirement (ADR
// 0020), as the server says: no deadline applies (no requirement, or they have a Second
// factor), they are in grace until a deadline, or their grace is over and the Workspace is
// withheld until they enroll.
export type SecondFactorStanding =
  | { kind: 'clear' }
  | { kind: 'grace'; endsAt: string }
  | { kind: 'blocked' }

export function secondFactorStanding(
  workspace:
    | Pick<SiteWorkspaceResource, 'secondFactorGraceEndsAt' | 'secondFactorWithheld'>
    | undefined,
): SecondFactorStanding {
  if (workspace?.secondFactorWithheld) {
    return { kind: 'blocked' }
  }
  const endsAt = workspace?.secondFactorGraceEndsAt
  return endsAt ? { kind: 'grace', endsAt } : { kind: 'clear' }
}
