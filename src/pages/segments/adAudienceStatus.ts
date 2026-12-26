import type { StatusType } from '../../components/StatusIndicator.tsx'
import { SiteAdAudienceState, SiteAdAudienceWanted } from '../../generated/site-orval/models.ts'
import type {
  SiteAdAudienceHold,
  SiteAdAudienceIssue,
  SiteAdAudienceResource,
} from '../../generated/site-orval/models.ts'
import { minutesUntil } from '../../utils/datetime.ts'

// What an Ad audience's row says and offers, read from what the API answers (ADR 0402).

// The one status of an Ad audience: of two that could apply, the one to act on first.
export type AdAudienceStatus =
  | 'deleting'
  | 'notDeleted'
  | 'syncFailing'
  | SiteAdAudienceHold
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

// The sentence under the status: what is so and what the Member can do. A failed sync and a failed
// deletion say which failure it was, so their statuses have no sentence of their own.
export type AdAudienceExplanation =
  | Exclude<AdAudienceStatus, 'notDeleted' | 'syncFailing'>
  | SiteAdAudienceIssue
  | 'deletionSetupRequired'
  | 'missingListStays'
  | 'tooFewPeople'

export function adAudienceStatus(audience: SiteAdAudienceResource): AdAudienceStatus {
  const { wanted, hold, issue, state, listMayStand } = audience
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
    return listMayStand ? 'notDeleted' : state
  }
  return issue ? 'syncFailing' : state
}

export function adAudienceExplanation(audience: SiteAdAudienceResource): AdAudienceExplanation {
  const { wanted, hold, issue, state, listMayStand } = audience
  if (hold) {
    return hold
  }
  if (wanted === SiteAdAudienceWanted.removed) {
    if (issue === 'setupRequired') {
      return 'deletionSetupRequired'
    }
    return issue ?? 'deleting'
  }
  if (state === SiteAdAudienceState.missing) {
    return listMayStand ? 'missingListStays' : state
  }
  // A platform that publishes no smallest list has no number to name.
  if (!issue && state === SiteAdAudienceState.tooSmall && audience.minimumMembers === 0) {
    return 'tooFewPeople'
  }
  return issue ?? state
}

const MINUTES_A_DAY = 24 * 60

// Whether the platform may keep a list that holds people who have left since: nothing replaces it
// (a hold, an issue) or it is older than a day. A list never reported processed is as old as the
// statement it was sent on.
export function listIsStale(audience: SiteAdAudienceResource): boolean {
  const { listMayStand, hold, issue, lastListAt, statedAt } = audience
  if (!listMayStand) {
    return false
  }
  return Boolean(hold ?? issue) || minutesUntil(lastListAt ?? statedAt) < -MINUTES_A_DAY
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
    turnOffAndKeep: kept && (!lost || audience.listMayStand),
    leave: !kept && failing,
  }
}
