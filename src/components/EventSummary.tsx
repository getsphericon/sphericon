import { Text, Tooltip } from '@mantine/core'
import { linkOptions } from '@tanstack/react-router'
import { useTranslation } from 'react-i18next'

import { SystemEventAction } from '../generated/site/types.gen.ts'
import type { JsonObject, SiteEventResource } from '../generated/site/types.gen.ts'
import { Route as automationRoute } from '../routes/workspaces/$workspaceId/automations/$automationId/index.tsx'
import { Route as broadcastReportRoute } from '../routes/workspaces/$workspaceId/broadcasts/$broadcastId/report.tsx'
import { Route as tagsRoute } from '../routes/workspaces/$workspaceId/tags/index.tsx'
import { displayValue } from '../utils/displayValue.ts'
import { shortUrl } from '../utils/shortUrl.ts'
import { PAGE_VIEW_ACTION } from '../utils/systemEvents.ts'
import { EventActionName } from './EventActionName.tsx'
import { AnchorLink } from './RouterLink.tsx'

interface Row {
  workspaceId: string
  event: SiteEventResource
}

// EventSummary is an Event's row in a feed (a Contact's events, the Activity feed): a System event
// about a Contact names what it is about, the Tag, the Custom field or the Automation, as the
// server resolved it, a link while that still exists; a page view names the page. Any other Event
// shows its action by its words (EventActionName).
export function EventSummary({ workspaceId, event }: Row) {
  const { t } = useTranslation()
  const row = { workspaceId, event }
  switch (event.action) {
    case SystemEventAction.CONTACT_TAGGED:
      return <TagChange {...row} verb={t(($) => $.eventRows.tagged)} />
    case SystemEventAction.CONTACT_UNTAGGED:
      return <TagChange {...row} verb={t(($) => $.eventRows.untagged)} />
    case SystemEventAction.CONTACT_FIELD_CHANGED:
      return <FieldChange event={event} />
    case SystemEventAction.AUTOMATION_ENROLLED:
      return <EnrollmentChange {...row} verb={t(($) => $.eventRows.entered)} />
    case SystemEventAction.AUTOMATION_COMPLETED:
      return <EnrollmentChange {...row} verb={t(($) => $.eventRows.completed)} />
    case SystemEventAction.AUTOMATION_GOAL_REACHED:
      return <EnrollmentChange {...row} verb={t(($) => $.eventRows.reachedGoalOf)} />
    case SystemEventAction.AUTOMATION_EXITED:
      return <EnrollmentChange {...row} verb={t(($) => $.eventRows.left)} />
    case PAGE_VIEW_ACTION:
      return <PageView event={event} />
    case SystemEventAction.EMAIL_SENT:
      return <EmailEvent {...row} prefix={t(($) => $.eventRows.wasSent)} />
    case SystemEventAction.EMAIL_DELIVERED:
      return <EmailEvent {...row} prefix={t(($) => $.eventRows.received)} />
    case SystemEventAction.EMAIL_DELAYED:
      return <EmailEvent {...row} prefix={t(($) => $.eventRows.delayed)} />
    case SystemEventAction.EMAIL_DROPPED:
      return <EmailEvent {...row} prefix={t(($) => $.eventRows.dropped)} />
    case SystemEventAction.EMAIL_OPENED:
      return <EmailEvent {...row} prefix={t(($) => $.eventRows.opened)} />
    case SystemEventAction.EMAIL_UNSUBSCRIBED:
      return <EmailEvent {...row} prefix={t(($) => $.eventRows.unsubscribedFrom)} />
    case SystemEventAction.EMAIL_COMPLAINED:
      return (
        <EmailEvent
          {...row}
          prefix={t(($) => $.eventRows.marked)}
          suffix={t(($) => $.eventRows.asSpam)}
        />
      )
    case SystemEventAction.EMAIL_BOUNCED:
      return <BouncedEmail {...row} />
    case SystemEventAction.EMAIL_CLICKED:
      return <ClickedLink {...row} />
    case SystemEventAction.SMS_UNDELIVERED:
      return <SmsUndelivered event={event} />
    default:
      return <EventActionName action={event.action} />
  }
}

// text is a property of the Event as text, undefined when it is absent or empty.
function text(properties: JsonObject | null | undefined, key: string): string | undefined {
  return displayValue(properties?.[key])
}

// subjectOf is the subject of the email an Event is about, undefined when its message kept none.
function subjectOf(event: SiteEventResource): string | undefined {
  return event.emailSubject === null || event.emailSubject === '' ? undefined : event.emailSubject
}

// Verb is the row's verb, its action's code on hover as EventActionName's.
function Verb({ action, children }: { action: string; children: string }) {
  return (
    <Tooltip label={action}>
      <Text span inherit>
        {children}
      </Text>
    </Tooltip>
  )
}

function TagChange({ workspaceId, event, verb }: Row & { verb: string }) {
  const { t } = useTranslation()
  const { tag } = event
  if (tag === null) {
    return <EventActionName action={event.action} />
  }
  const quoted = t(($) => $.eventRows.quoted, { name: tag.name })
  return (
    <Text span inherit>
      <Verb action={event.action}>{verb}</Verb>{' '}
      {tag.id === null ? (
        quoted
      ) : (
        <AnchorLink to={tagsRoute.to} params={{ workspaceId }}>
          {quoted}
        </AnchorLink>
      )}
    </Text>
  )
}

// FieldChange names the Custom field by its name, or by its key once it is no longer defined.
function FieldChange({ event }: { event: SiteEventResource }) {
  const { t } = useTranslation()
  const { customField } = event
  if (customField === null) {
    return <EventActionName action={event.action} />
  }
  const field = customField.name
  const value = text(event.properties, 'value')
  return (
    <Verb action={event.action}>
      {value === undefined
        ? t(($) => $.eventRows.fieldCleared, { field })
        : t(($) => $.eventRows.fieldSet, { field, value })}
    </Verb>
  )
}

function EnrollmentChange({ workspaceId, event, verb }: Row & { verb: string }) {
  const { t } = useTranslation()
  const { automation } = event
  if (automation !== null && automation.id !== null) {
    return (
      <Text span inherit>
        <Verb action={event.action}>{verb}</Verb>{' '}
        <AnchorLink to={automationRoute.to} params={{ workspaceId, automationId: automation.id }}>
          {t(($) => $.eventRows.quoted, { name: automation.name })}
        </AnchorLink>
      </Text>
    )
  }
  // An Automation purged since is named by the action's words alone.
  return <EventActionName action={event.action} />
}

// sentBy is the link to the Broadcast or the Automation that sent the email an Event is about,
// while that still exists; undefined when neither does.
function sentBy({ workspaceId, event }: Row) {
  const { broadcast, automation } = event
  if (broadcast !== null && broadcast.id !== null) {
    return linkOptions({
      to: broadcastReportRoute.to,
      params: { workspaceId, broadcastId: broadcast.id },
    })
  }
  if (automation !== null && automation.id !== null) {
    return linkOptions({
      to: automationRoute.to,
      params: { workspaceId, automationId: automation.id },
    })
  }
  return undefined
}

// EmailSubject is the subject of the email an Event is about, quoted, a link to the Broadcast or
// the Automation that sent it while that still exists. A Broadcast or an Automation that is gone
// leaves the subject plain.
function EmailSubject({ workspaceId, event, subject }: Row & { subject: string }) {
  const { t } = useTranslation()
  const quoted = t(($) => $.eventRows.quoted, { name: subject })
  const link = sentBy({ workspaceId, event })
  return link === undefined ? quoted : <AnchorLink {...link}>{quoted}</AnchorLink>
}

// EmailEvent is the row of an email System event: its verb, the subject the Contact received, and
// what follows it. An Event whose email kept no subject (erased with the Contact) shows the
// action's words alone.
function EmailEvent({
  workspaceId,
  event,
  prefix,
  suffix,
}: Row & { prefix: string; suffix?: string }) {
  const subject = subjectOf(event)
  if (subject === undefined) {
    return <EventActionName action={event.action} />
  }
  return (
    <Text span inherit>
      <Verb action={event.action}>{prefix}</Verb>{' '}
      <EmailSubject workspaceId={workspaceId} event={event} subject={subject} />
      {suffix === undefined ? null : ` ${suffix}`}
    </Text>
  )
}

// ClickedLink is the row of a click: the link without its scheme, a long one shortened with the
// whole one on hover, then the email it was in.
function ClickedLink({ workspaceId, event }: Row) {
  const { t } = useTranslation()
  const subject = subjectOf(event)
  const url = text(event.properties, 'url')
  if (subject === undefined || url === undefined) {
    return <EventActionName action={event.action} />
  }
  return (
    <Text span inherit>
      <Verb action={event.action}>{t(($) => $.eventRows.clicked)}</Verb>{' '}
      <Tooltip label={url}>
        <Text span inherit>
          {shortUrl(url)}
        </Text>
      </Tooltip>{' '}
      {t(($) => $.eventRows.in)}{' '}
      <EmailSubject workspaceId={workspaceId} event={event} subject={subject} />
    </Text>
  )
}

// BouncedEmail is the row of a bounce: whether it was hard or soft, when the provider said so.
function BouncedEmail(row: Row) {
  const { t } = useTranslation()
  const byKind: Record<string, string> = {
    hard: t(($) => $.eventRows.bouncedHard),
    soft: t(($) => $.eventRows.bouncedSoft),
  }
  const kind = text(row.event.properties, 'bounceKind') ?? ''
  return <EmailEvent {...row} prefix={byKind[kind] ?? t(($) => $.eventRows.bounced)} />
}

// SmsUndelivered is the row of a text the provider could not deliver: its words, and the provider's
// error code when it gave one.
function SmsUndelivered({ event }: { event: SiteEventResource }) {
  const { t } = useTranslation()
  const code = text(event.properties, 'errorCode')
  if (code === undefined) {
    return <EventActionName action={event.action} />
  }
  return <Verb action={event.action}>{t(($) => $.eventRows.smsUndelivered, { code })}</Verb>
}

function PageView({ event }: { event: SiteEventResource }) {
  const { t } = useTranslation()
  const page = text(event.properties, 'title') ?? text(event.properties, 'path')
  if (page === undefined) {
    return <EventActionName action={event.action} />
  }
  return (
    <Tooltip label={text(event.properties, 'url') ?? event.action}>
      <Text span inherit>
        {t(($) => $.eventRows.visited, { name: page })}
      </Text>
    </Tooltip>
  )
}
