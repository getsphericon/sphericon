import type { StatusType } from '../../components/StatusIndicator.tsx'
import { SiteAdAudienceState, SiteAdAudienceWanted } from '../../generated/site-orval/models.ts'
import type { SiteAdAudienceResource } from '../../generated/site-orval/models.ts'
import { minutesUntil } from '../../utils/datetime.ts'

// What an Ad audience's row says and offers, read from what the API answers (ADR 0402).

// The one status of an Ad audience: of two that could apply, the one to act on first.
export type AdAudienceStatus =
  | 'deleting'
  | 'notDeleted'
  | 'connectionPaused'
  | 'connectionRefused'
  | 'connectionSettings'
  | 'syncFailing'
  | SiteAdAudienceState

export const STATUS_TYPES: Record<AdAudienceStatus, StatusType> = {
  deleting: 'inProgress',
  notDeleted: 'warning',
  connectionPaused: 'stopped',
  connectionRefused: 'error',
  connectionSettings: 'error',
  syncFailing: 'warning',
  pending: 'pending',
  processing: 'inProgress',
  ready: 'success',
  tooSmall: 'warning',
  failed: 'error',
  missing: 'error',
}

// The sentence under the status: what is so and what the Member can do.
export type AdAudienceExplanation =
  | AdAudienceStatus
  | NonNullable<SiteAdAudienceResource['issue']>
  | 'deletionSetupRequired'

export function adAudienceStatus(audience: SiteAdAudienceResource): AdAudienceStatus {
  const { wanted, hold, issue, state } = audience
  if (wanted === SiteAdAudienceWanted.removed) {
    if (hold ?? issue) {
      return 'notDeleted'
    }
    return 'deleting'
  }
  if (hold) {
    return hold
  }
  if (state === SiteAdAudienceState.missing) {
    return state
  }
  return issue ? 'syncFailing' : state
}

export function adAudienceExplanation(audience: SiteAdAudienceResource): AdAudienceExplanation {
  const { wanted, hold, issue } = audience
  const status = adAudienceStatus(audience)
  if (status === 'syncFailing' && issue) {
    return issue
  }
  if (wanted === SiteAdAudienceWanted.removed) {
    if (hold) {
      return hold
    }
    if (issue === 'setupRequired') {
      return 'deletionSetupRequired'
    }
    return issue ?? status
  }
  return status
}

const MINUTES_A_DAY = 24 * 60

// Whether the platform keeps a list that may hold people who have left since: nothing replaces it
// (a hold, an issue) or the last one it took is older than a day. A list the platform lost, or one it
// never took, holds nobody.
export function listIsStale(audience: SiteAdAudienceResource): boolean {
  const { hold, issue, state, lastListAt } = audience
  if (lastListAt === null || state === SiteAdAudienceState.missing) {
    return false
  }
  return Boolean(hold ?? issue) || minutesUntil(lastListAt) < -MINUTES_A_DAY
}

export function adAudienceActions(
  audience: SiteAdAudienceResource,
  segment: { version: number; archived: boolean },
) {
  const kept = audience.wanted === SiteAdAudienceWanted.on
  const lost = audience.state === SiteAdAudienceState.missing
  const held = audience.hold !== null
  const failing = held || audience.issue !== null
  return {
    sync: kept && !held && !lost,
    // A deletion that goes through by itself needs nothing.
    retryDeletion: !kept && !held && audience.issue !== null,
    takeVersion: kept && !lost && !segment.archived && segment.version > audience.segmentVersion,
    turnOnAgain: kept && lost && !segment.archived,
    turnOff: kept,
    turnOffAndKeep: kept && !lost,
    leave: !kept && failing,
  }
}
