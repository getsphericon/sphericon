import { omit } from 'es-toolkit'
import { z } from 'zod'

import {
  AuditAction as zAuditAction,
  AuditActorKind as zAuditActorKind,
} from '../generated/site-orval/forms.ts'
import type { AuditActor } from '../generated/site-orval/models.ts'
import { nextDay, startOfDay } from './datetime.ts'

// The Audit log filter lives in the settings route's search, so a Change history link
// (and a reload) opens the log already narrowed. Every field is optional text; `from`
// and `to` are calendar days (YYYY-MM-DD). A day that is no calendar day, an actor kind or an
// action the contract does not know (an old link) is dropped rather than sent.
// Coerced because the router parses an all-digit value (an id) back to a number.
const optionalText = z.coerce.string().optional().catch(undefined)
const optionalDay = z.iso.date().optional().catch(undefined)

export const auditFilterSchema = z.object({
  from: optionalDay,
  to: optionalDay,
  actorKind: zAuditActorKind.optional().catch(undefined),
  actorId: optionalText,
  action: zAuditAction.optional().catch(undefined),
  targetType: optionalText,
  targetId: optionalText,
  ip: optionalText,
  requestId: optionalText,
})

export type AuditFilter = z.infer<typeof auditFilterSchema>

// The Audit entry target types a Change history link can point at.
export const AUDIT_TARGET_WEBHOOK_ENDPOINT = 'webhook_endpoint'
export const AUDIT_TARGET_INTEGRATION = 'integration'

// auditQuery maps the filter to the API's query: the period's days become an inclusive
// start and an exclusive end (the start of the day after `to`), in the User time zone
// (ADR 0068), undefined for the browser's.
export function auditQuery(filter: AuditFilter, timeZone?: string) {
  return {
    ...(filter.from ? { from: startOfDay(filter.from, timeZone) } : {}),
    ...(filter.to ? { to: startOfDay(nextDay(filter.to), timeZone) } : {}),
    ...(filter.actorKind ? { actorKind: filter.actorKind } : {}),
    ...(filter.actorId ? { actorId: filter.actorId } : {}),
    ...(filter.action ? { action: filter.action } : {}),
    ...(filter.targetType ? { targetType: filter.targetType } : {}),
    ...(filter.targetId ? { targetId: filter.targetId } : {}),
    ...(filter.ip ? { ip: filter.ip } : {}),
    ...(filter.requestId ? { requestId: filter.requestId } : {}),
  }
}

// The size of a page of the log.
const AUDIT_PAGE_SIZE = 25

// auditListParams is the query of one page of the log: the filter's, and the page by number.
export function auditListParams(filter: AuditFilter, page: number, timeZone?: string) {
  return { ...auditQuery(filter, timeZone), page, pageSize: AUDIT_PAGE_SIZE }
}

// An actor as the "By" filter offers it: a kind, and an id unless the kind has none.
type AuditActorRef = Pick<AuditActor, 'kind' | 'id'>

// actorValue is the "By" select's value of an actor: its kind, then its id when it has one.
export function actorValue(actor: AuditActorRef) {
  return actor.id ? `${actor.kind}:${actor.id}` : actor.kind
}

// filterActorValue is the "By" select's value for the actor the filter narrows to.
export function filterActorValue(filter: AuditFilter) {
  return filter.actorKind
    ? actorValue({ kind: filter.actorKind, id: filter.actorId ?? null })
    : null
}

// withActor narrows the filter to the actor of a "By" select value, or, for none or a value
// it cannot read, to every actor.
export function withActor(filter: AuditFilter, value: string | null): AuditFilter {
  const rest = omit(filter, ['actorKind', 'actorId'])
  const separator = value?.indexOf(':') ?? -1
  const kind = zAuditActorKind.safeParse(separator < 0 ? value : value?.slice(0, separator))
  if (!kind.success) {
    return rest
  }
  const id = separator < 0 ? undefined : value?.slice(separator + 1)
  return { ...rest, actorKind: kind.data, ...(id ? { actorId: id } : {}) }
}

// withPeriod narrows the filter to the days of a picked range. A range picked by half (its
// first day only) is not a period yet: it answers undefined and the filter stays as it is.
export function withPeriod(
  filter: AuditFilter,
  [from, to]: [string | null, string | null],
): AuditFilter | undefined {
  const rest = omit(filter, ['from', 'to'])
  if (from && to) {
    return { ...rest, from, to }
  }
  return from || to ? undefined : rest
}

// The filters that narrow to one value no select offers: set by following a link or by
// clicking a value in an entry, and shown as chips that remove them.
const CHIP_FIELDS = ['actorId', 'targetId', 'ip', 'requestId'] as const

export type AuditChipField = (typeof CHIP_FIELDS)[number]

// filterChips lists the filter's chip fields that are set. An actor id the "By" select
// already shows (its kind is set too) is no chip.
export function filterChips(filter: AuditFilter) {
  return CHIP_FIELDS.flatMap((field) => {
    const value = filter[field]
    const shownBySelect = field === 'actorId' && filter.actorKind
    return value && !shownBySelect ? [{ field, value }] : []
  })
}

// withAction narrows the filter to the action of the action select's value, or, for none or
// a value the contract does not know, to every action.
export function withAction(filter: AuditFilter, value: string | null): AuditFilter {
  const rest = omit(filter, ['action'])
  const action = zAuditAction.safeParse(value)
  return action.success ? { ...rest, action: action.data } : rest
}

// withValue narrows the filter by one field, or, for an empty value, stops narrowing by it.
export function withValue(
  filter: AuditFilter,
  field: 'targetType' | AuditChipField,
  value: string | null | undefined,
): AuditFilter {
  const rest = omit(filter, [field])
  return value ? { ...rest, [field]: value } : rest
}
