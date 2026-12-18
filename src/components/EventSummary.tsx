import { Text, Tooltip } from '@mantine/core'
import { linkOptions } from '@tanstack/react-router'
import { Trans, useTranslation } from 'react-i18next'

import { SendingSourceKind, SystemEventAction } from '../generated/site/types.gen.ts'
import type { JsonObject, SiteEventResource } from '../generated/site/types.gen.ts'
import { Route as automationReportRoute } from '../routes/workspaces/$workspaceId/automations/$automationId/report.tsx'
import { Route as onsiteFormRoute } from '../routes/workspaces/$workspaceId/onsite-forms/$onsiteFormId/index.tsx'
import { Route as tagsRoute } from '../routes/workspaces/$workspaceId/tags/index.tsx'
import { broadcastRoutes } from '../utils/broadcastRoutes.ts'
import { displayValue } from '../utils/displayValue.ts'
import { shortUrl } from '../utils/shortUrl.ts'
import { PAGE_VIEW_ACTION } from '../utils/systemEvents.ts'
import { ActionName } from './ActionName.tsx'
import { EventActionName } from './EventActionName.tsx'
import { AnchorLink } from './RouterLink.tsx'

interface Row {
  workspaceId: string
  event: SiteEventResource
}

// The unsubscribes of every Channel, whose rows say alike what the person left (Unsubscribed).
const UNSUBSCRIBE_ACTIONS: ReadonlySet<string> = new Set([
  SystemEventAction.EMAIL_UNSUBSCRIBED,
  SystemEventAction.SMS_UNSUBSCRIBED,
  SystemEventAction.TELEGRAM_UNSUBSCRIBED,
])

const ENROLLMENT_ACTIONS: ReadonlySet<string> = new Set([
  SystemEventAction.AUTOMATION_ENROLLED,
  SystemEventAction.AUTOMATION_COMPLETED,
  SystemEventAction.AUTOMATION_GOAL_REACHED,
  SystemEventAction.AUTOMATION_EXITED,
  SystemEventAction.AUTOMATION_FAILED,
])

// EventSummary is an Event's row in a feed (a Contact's events, the Activity feed): a System event
// about a Contact names what it is about, the Tag, the Custom field or the Automation, as the
// server resolved it, a link while that still exists; an unsubscribe names what the person left;
// a page view names the page. Any other Event shows its action by its words (EventActionName).
export function EventSummary({ workspaceId, event }: Row) {
  const { t } = useTranslation()
  const row = { workspaceId, event }
  if (UNSUBSCRIBE_ACTIONS.has(event.action)) {
    return <Unsubscribed {...row} />
  }
  if (ENROLLMENT_ACTIONS.has(event.action)) {
    return <EnrollmentChange {...row} />
  }
  switch (event.action) {
    case SystemEventAction.CONTACT_TAGGED:
      return <TagChange {...row} verb={t(($) => $.eventRows.tagged)} />
    case SystemEventAction.CONTACT_UNTAGGED:
      return <TagChange {...row} verb={t(($) => $.eventRows.untagged)} />
    case SystemEventAction.CONTACT_FIELD_CHANGED:
      return <FieldChange event={event} />
    case SystemEventAction.ONSITE_FORM_SUBMITTED:
      return <OnsiteFormSubmit {...row} />
    case SystemEventAction.EMAIL_RESUBSCRIBED:
      return <Resubscribed {...row} />
    case PAGE_VIEW_ACTION:
      return <PageView event={event} />
    default:
      return <MessageEventSummary {...row} />
  }
}

function MessageEventSummary(row: Row) {
  const { t } = useTranslation()
  const { event } = row
  switch (event.action) {
    case SystemEventAction.MESSAGE_SENT:
      return <MessageSent {...row} />
    case SystemEventAction.MESSAGE_DELIVERED:
      return <DeliveredMessage {...row} />
    case SystemEventAction.EMAIL_DELAYED:
      return <EmailEvent {...row} prefix={t(($) => $.eventRows.delayed)} />
    case SystemEventAction.EMAIL_DROPPED:
      return <EmailEvent {...row} prefix={t(($) => $.eventRows.dropped)} />
    case SystemEventAction.EMAIL_OPENED:
      return <EmailEvent {...row} prefix={t(($) => $.eventRows.opened)} />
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
    case SystemEventAction.MESSAGE_CLICKED:
      return <ClickedLink {...row} />
    case SystemEventAction.MESSAGE_UNDELIVERED:
      return <SmsUndelivered event={event} />
    default:
      return <EventLabel event={event} />
  }
}

function DeliveredMessage(row: Row) {
  const { t } = useTranslation()
  switch (row.event.channel) {
    case 'email':
      return <EmailEvent {...row} prefix={t(($) => $.eventRows.received)} />
    case 'sms':
    case 'telegram':
    case undefined:
      break
  }
  return <EventLabel event={row.event} />
}

function MessageSent(row: Row) {
  const { t } = useTranslation()
  switch (row.event.channel) {
    case 'email':
      return <EmailEvent {...row} prefix={t(($) => $.eventRows.wasSent)} />
    case 'sms':
    case 'telegram':
    case undefined:
      break
  }
  return <EventLabel event={row.event} />
}

function EventLabel({ event }: { event: SiteEventResource }) {
  const { t } = useTranslation()
  const source =
    event.system?.action === SystemEventAction.CONTACT_CREATED && event.system.properties?.source
  if (!source) {
    return <EventActionName action={event.action} />
  }
  return (
    <ActionName
      action={event.action}
      label={t(($) => $.eventRows.contactCreated, {
        source: t(($) => $.eventRows.contactSources[source]),
      })}
    />
  )
}

// text is a property of the Event as text, undefined when it is absent or empty.
function text(properties: JsonObject | null | undefined, key: string): string | undefined {
  return displayValue(properties?.[key])
}

function OnsiteFormSubmit({ workspaceId, event }: Row) {
  const { t } = useTranslation()
  const formId = text(event.properties, 'formId')
  const formName = text(event.properties, 'formName')
  const version = text(event.properties, 'version') ?? text(event.properties, 'versionId')
  if (!formId || !version) {
    return <EventActionName action={event.action} />
  }
  const link = linkOptions({
    to: onsiteFormRoute.to,
    params: { workspaceId, onsiteFormId: formId },
  })
  return (
    <Text span inherit>
      <Trans
        t={t}
        i18nKey={($) => $.eventRows.onsiteFormSubmitted}
        components={{ formLink: <AnchorLink {...link} /> }}
        values={{ name: formName ?? formId, version }}
      />
    </Text>
  )
}

// subjectOf is the subject of the email an Event is about, undefined when its message kept none.
function subjectOf(event: SiteEventResource): string | undefined {
  return event.emailSubject === null || event.emailSubject === '' ? undefined : event.emailSubject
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
      <ActionName action={event.action} label={verb} />{' '}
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
  const change =
    event.system?.action === SystemEventAction.CONTACT_FIELD_CHANGED
      ? event.system.properties
      : undefined
  const coreField = change?.fieldKind === 'core' ? change.coreField : undefined
  const field = coreField ? t(($) => $.eventRows.coreFields[coreField]) : event.customField?.name
  if (field === undefined) {
    return <EventActionName action={event.action} />
  }
  const value = text(event.properties, 'newValue')
  return (
    <ActionName
      action={event.action}
      label={
        event.properties?.operation === 'cleared'
          ? t(($) => $.eventRows.fieldCleared, { field })
          : t(($) => $.eventRows.fieldSet, { field, value: value ?? '' })
      }
    />
  )
}

// AutomationName is the Automation an Event names, quoted, a link to its report.
function AutomationName({
  workspaceId,
  id,
  name,
}: {
  workspaceId: string
  id: string
  name: string
}) {
  const { t } = useTranslation()
  return (
    <AnchorLink to={automationReportRoute.to} params={{ workspaceId, automationId: id }}>
      {t(($) => $.eventRows.quoted, { name })}
    </AnchorLink>
  )
}

function EnrollmentChange({ workspaceId, event }: Row) {
  const { t } = useTranslation()
  const { automation, system } = event
  const verbs: Record<string, string> = {
    [SystemEventAction.AUTOMATION_ENROLLED]: t(($) => $.eventRows.entered),
    [SystemEventAction.AUTOMATION_COMPLETED]: t(($) => $.eventRows.completed),
    [SystemEventAction.AUTOMATION_GOAL_REACHED]: t(($) => $.eventRows.reachedGoalOf),
    [SystemEventAction.AUTOMATION_EXITED]: t(($) => $.eventRows.left),
    [SystemEventAction.AUTOMATION_FAILED]: t(($) => $.eventRows.enrollmentFailed),
  }
  const exitReason =
    system?.action === SystemEventAction.AUTOMATION_EXITED ? system.properties?.reason : undefined
  const failureKind =
    system?.action === SystemEventAction.AUTOMATION_FAILED
      ? system.properties?.failureKind
      : undefined
  let reason
  if (exitReason) {
    reason = t(($) => $.automations.exitReason[exitReason])
  } else if (failureKind === 'http_status') {
    reason = t(($) => $.eventRows.httpFailure)
  } else if (failureKind) {
    reason = t(($) => $.automations.failureKind[failureKind])
  }
  return (
    <Text span inherit>
      {automation !== null && automation.id !== null ? (
        <>
          <ActionName action={event.action} label={verbs[event.action] ?? event.action} />{' '}
          <AutomationName workspaceId={workspaceId} id={automation.id} name={automation.name} />
        </>
      ) : (
        <EventActionName action={event.action} />
      )}
      {reason ? ` · ${reason}` : null}
    </Text>
  )
}

// sentBy is the link to the Broadcast or the Automation that sent the email an Event is about,
// while that still exists; undefined when neither does. A Broadcast opens on its Channel's report.
function sentBy({ workspaceId, event }: Row) {
  const { broadcast, automation } = event
  if (broadcast !== null) {
    return linkOptions({
      to: broadcastRoutes[broadcast.channel].report,
      params: { workspaceId, broadcastId: broadcast.id },
    })
  }
  if (automation !== null && automation.id !== null) {
    return linkOptions({
      to: automationReportRoute.to,
      params: { workspaceId, automationId: automation.id },
    })
  }
  return undefined
}

// SentMessage names the message an Event is about (an email by its subject, a message without one
// by its sender's name), quoted, a link to the Broadcast or the Automation that sent it while that
// still exists. A Broadcast or an Automation that is gone leaves the name plain.
function SentMessage({ workspaceId, event, name }: Row & { name: string }) {
  const { t } = useTranslation()
  const quoted = t(($) => $.eventRows.quoted, { name })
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
      <ActionName action={event.action} label={prefix} />{' '}
      <SentMessage workspaceId={workspaceId} event={event} name={subject} />
      {suffix === undefined ? null : ` ${suffix}`}
    </Text>
  )
}

// Unsubscribed is the row of an unsubscribe: what the person left, and the message they left it by
// when they left by one. Without a scope it can name, it shows the action's words.
function Unsubscribed(row: Row) {
  const { t } = useTranslation()
  const scope = useUnsubscribeScope(row)
  if (scope === undefined) {
    return <EventActionName action={row.event.action} />
  }
  const message = unsubscribeMessage(row)
  return (
    <Text span inherit>
      <ActionName action={row.event.action} label={t(($) => $.eventRows.unsubscribedFrom)} />{' '}
      {scope}
      {message === undefined ? null : (
        <>
          {' '}
          {t(($) => $.eventRows.by)} {message}
        </>
      )}
    </Text>
  )
}

// useUnsubscribeScope names what an unsubscribe left, or what a return came back to: its property
// (sendingSource on an unsubscribe, source on email.resubscribed). An email opt-out left the Sending
// source the Event gives, whose Automation or Topic is the one the Event names; an SMS or a Telegram
// opt-out is always of everything on its Channel. Undefined for a source it cannot name: an unknown
// kind, or an Automation the Event no longer names.
function useUnsubscribeScope({ workspaceId, event }: Row, property = 'sendingSource') {
  const { t } = useTranslation()
  if (event.action === SystemEventAction.SMS_UNSUBSCRIBED) {
    return t(($) => $.eventRows.everythingOnSms)
  }
  if (event.action === SystemEventAction.TELEGRAM_UNSUBSCRIBED) {
    return t(($) => $.eventRows.everythingOnTelegram)
  }
  const kind = text(event.properties, property)
  if (kind === SendingSourceKind.EVERYTHING) {
    return t(($) => $.eventRows.everything)
  }
  if (kind === SendingSourceKind.BROADCASTS) {
    return t(($) => $.eventRows.allBroadcasts)
  }
  const { automation, topic } = event
  if (kind === SendingSourceKind.TOPIC && topic !== null) {
    return topic.name
  }
  if (kind === SendingSourceKind.AUTOMATION && automation !== null && automation.id !== null) {
    return <AutomationName workspaceId={workspaceId} id={automation.id} name={automation.name} />
  }
  return undefined
}

// Resubscribed is the row of an email address returning to a Sending source it had left, which
// the Event's source names: everything by a confirmed link, or the one source the customer's server
// lifted. Without a source it can name, it shows the action's words.
function Resubscribed(row: Row) {
  const { t } = useTranslation()
  const scope = useUnsubscribeScope(row, 'source')
  if (scope === undefined) {
    return <EventActionName action={row.event.action} />
  }
  return (
    <Text span inherit>
      <ActionName action={row.event.action} label={t(($) => $.eventRows.returnedTo)} /> {scope}
    </Text>
  )
}

// unsubscribeMessage names the message an unsubscribe answered: an email by its subject; a text or a
// Telegram message, which has none, by the Broadcast or the Automation that sent it. Each is a link
// to its sender while that still exists. Undefined when the opt-out answered no message (by hand,
// imported, a keyword) or the message is no longer known.
function unsubscribeMessage(row: Row) {
  if (row.event.action === SystemEventAction.EMAIL_UNSUBSCRIBED) {
    const subject = subjectOf(row.event)
    return subject === undefined ? undefined : <SentMessage {...row} name={subject} />
  }
  const sender = row.event.broadcast ?? row.event.automation
  if (sender === null) {
    return undefined
  }
  return <SentMessage {...row} name={sender.name} />
}

// ClickedLink is the row of a click: the link without its scheme, a long one shortened with the
// whole one on hover, then the message it was in.
function ClickedLink({ workspaceId, event }: Row) {
  const { t } = useTranslation()
  const subject = subjectOf(event) ?? event.broadcast?.name ?? event.automation?.name
  const url = text(event.properties, 'url')
  if (url === undefined) {
    return <EventActionName action={event.action} />
  }
  return (
    <Text span inherit>
      <ActionName action={event.action} label={t(($) => $.eventRows.clicked)} />{' '}
      <Tooltip label={url}>
        <Text span inherit>
          {shortUrl(url)}
        </Text>
      </Tooltip>
      {subject !== undefined && (
        <>
          {' '}
          {t(($) => $.eventRows.in)}{' '}
          <SentMessage workspaceId={workspaceId} event={event} name={subject} />
        </>
      )}
    </Text>
  )
}

// BouncedEmail is the row of a bounce: whether it was hard or soft, or a rejection of the sender or the
// message rather than of the address, when the provider said so.
function BouncedEmail(row: Row) {
  const { t } = useTranslation()
  const byKind: Record<string, string> = {
    hard: t(($) => $.eventRows.bouncedHard),
    soft: t(($) => $.eventRows.bouncedSoft),
    sender: t(($) => $.eventRows.bouncedSender),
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
  return <ActionName action={event.action} label={t(($) => $.eventRows.smsUndelivered, { code })} />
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
