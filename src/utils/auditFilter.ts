import { omit } from 'es-toolkit'
import { z } from 'zod'

import {
  AuditAction as zAuditAction,
  AuditActorKind as zAuditActorKind,
  OrganizationAuditAction as zOrganizationAuditAction,
} from '../generated/site-orval/forms.ts'
import type {
  AuditAction,
  AuditActor,
  OrganizationAuditAction,
} from '../generated/site-orval/models.ts'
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

// The filter of the Organization audit log, in its page's search: that log holds no target,
// client address or request id (ADR 0411), and has actions of its own.
export const organizationAuditFilterSchema = auditFilterSchema
  .pick({ from: true, to: true, actorKind: true, actorId: true })
  .extend({ action: zOrganizationAuditAction.optional().catch(undefined) })

export type OrganizationAuditFilter = z.infer<typeof organizationAuditFilterSchema>

// The filter of either log: every narrowing a log may have, with the actions of its own.
export type LogFilter<A extends AuditAction | OrganizationAuditAction> = Omit<
  AuditFilter,
  'action'
> & { action?: A | undefined }

type AnyAction = AuditAction | OrganizationAuditAction

// The Audit entry target types a Change history link can point at.
export const AUDIT_TARGET_WEBHOOK_ENDPOINT = 'webhook_endpoint'
export const AUDIT_TARGET_INTEGRATION = 'integration'

// auditQuery maps the filter to the API's query: the period's days become an inclusive
// start and an exclusive end (the start of the day after `to`), in the User time zone
// (ADR 0068), undefined for the browser's.
export function auditQuery<A extends AnyAction>(filter: LogFilter<A>, timeZone?: string) {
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

// An actor as the "By" filter offers it: a kind, and an id unless the kind has none.
type AuditActorRef = Pick<AuditActor, 'kind' | 'id'>

// actorValue is the "By" select's value of an actor: its kind, then its id when it has one.
export function actorValue(actor: AuditActorRef) {
  return actor.id ? `${actor.kind}:${actor.id}` : actor.kind
}

// filterActorValue is the "By" select's value for the actor the filter narrows to.
export function filterActorValue(filter: Pick<AuditFilter, 'actorKind' | 'actorId'>) {
  return filter.actorKind
    ? actorValue({ kind: filter.actorKind, id: filter.actorId ?? null })
    : null
}

// withActor narrows the filter to the actor of a "By" select value, or, for none or a value
// it cannot read, to every actor.
export function withActor<A extends AnyAction>(
  filter: LogFilter<A>,
  value: string | null,
): LogFilter<A> {
  const rest = omit(filter, ['actorKind', 'actorId'])
  const separator = value?.indexOf(':') ?? -1
  const kind = zAuditActorKind.safeParse(separator < 0 ? value : value?.slice(0, separator))
  if (!kind.success) {
    return rest
  }
  const id = separator < 0 ? undefined : value?.slice(separator + 1)
  return { ...rest, actorKind: kind.data, ...(id ? { actorId: id } : {}) }
}

// withPeriod narrows the filter to the days of a period, or, for none, to every day.
export function withPeriod<A extends AnyAction>(
  filter: LogFilter<A>,
  range: [string, string] | null,
): LogFilter<A> {
  const rest = omit(filter, ['from', 'to'])
  return range ? { ...rest, from: range[0], to: range[1] } : rest
}

// The filters that narrow to one value no select offers: set by following a link or by
// clicking a value in an entry, and shown as chips that remove them.
const CHIP_FIELDS = ['actorId', 'targetId', 'ip', 'requestId'] as const

export type AuditChipField = (typeof CHIP_FIELDS)[number]

// filterChips lists the filter's chip fields that are set. An actor id the "By" select
// already shows (its kind is set too) is no chip.
export function filterChips<A extends AnyAction>(filter: LogFilter<A>) {
  return CHIP_FIELDS.flatMap((field) => {
    const value = filter[field]
    const shownBySelect = field === 'actorId' && filter.actorKind
    return value && !shownBySelect ? [{ field, value }] : []
  })
}

// withAction narrows the filter to the action of the action select's value, or, for none or
// a value `actions`, the log's own, does not know, to every action.
export function withAction<A extends AnyAction>(
  filter: LogFilter<A>,
  value: string | null,
  actions: z.ZodType<A>,
): LogFilter<A> {
  const rest = omit(filter, ['action'])
  const action = actions.safeParse(value)
  return action.success ? { ...rest, action: action.data } : rest
}

// withValue narrows the filter by one field, or, for an empty value, stops narrowing by it.
export function withValue<A extends AnyAction>(
  filter: LogFilter<A>,
  field: 'targetType' | AuditChipField,
  value: string | null | undefined,
): LogFilter<A> {
  const rest = omit(filter, [field])
  return value ? { ...rest, [field]: value } : rest
}

// withCurrent offers the values of the log, and the filter's own value even when the log no
// longer holds it, so a select never hides a filter that is applied.
export function withCurrent<T extends string>(values: T[], current: T | undefined) {
  return current && !values.includes(current) ? [current, ...values] : values
}
