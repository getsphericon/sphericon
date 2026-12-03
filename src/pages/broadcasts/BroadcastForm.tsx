import {
  Accordion,
  Alert,
  Button,
  Group,
  Menu,
  SegmentedControl,
  Select,
  Stack,
  Text,
  TextInput,
  ThemeIcon,
} from '@mantine/core'
import { useDidUpdate } from '@mantine/hooks'
import { IconAlertTriangle, IconCheck, IconExclamationMark } from '@tabler/icons-react'
import { useQuery } from '@tanstack/react-query'
import { useState } from 'react'
import type { ReactNode } from 'react'
import { useTranslation } from 'react-i18next'

import { LintWarnings } from '../../components/LintWarnings.tsx'
import { MessageEditor } from '../../components/MessageEditor.tsx'
import { PostalAddressNotice } from '../../components/PostalAddressNotice.tsx'
import { AnchorLink } from '../../components/RouterLink.tsx'
import { SmsContentEditor } from '../../components/sms/SmsContentEditor.tsx'
import { TelegramContentEditor } from '../../components/telegram/TelegramContentEditor.tsx'
import {
  siteIntegrationsListOptions,
  siteSegmentsListOptions,
  siteSendingDomainsListOptions,
  siteTemplatesListOptions,
} from '../../generated/site/@tanstack/react-query.gen.ts'
import type {
  BroadcastChannel,
  CreateBroadcastInput,
  SiteBroadcastResource,
  SiteSegmentResource,
  TelegramButton,
} from '../../generated/site/types.gen.ts'
import {
  zBroadcastChannel,
  zSiteSegmentsListQuery,
  zSiteSendingDomainsListQuery,
  zSiteTemplatesListQuery,
} from '../../generated/site/zod.gen.ts'
import { useConfirmation } from '../../hooks/useConfirmation.tsx'
import { useFormat } from '../../hooks/useFormat.ts'
import type { ResourceFormProps } from '../../resources/defineResource.tsx'
import { Route as workspaceRoute } from '../../routes/workspaces/$workspaceId/route.tsx'
import { Route as newSegmentRoute } from '../../routes/workspaces/$workspaceId/segments/new.tsx'
import { Route as emailRoute } from '../../routes/workspaces/$workspaceId/settings/channels/email.tsx'
import { maxPageSize } from '../../utils/bounds.ts'
import { joinEmail, splitEmail } from '../../utils/emailAddress.ts'
import type { MessageDoc } from '../../utils/messageDoc.ts'
import { BROADCAST_FORM_ID, useBroadcastChecklist } from './broadcastChecklist.ts'
import { SendCapWarning } from './SendCapWarning.tsx'

export interface BroadcastValues {
  name: string
  // Fixed when the Broadcast is created (ADR 0080).
  channel: string
  subject: string
  fromName: string
  fromEmail: string
  // Who it goes to: a Segment's id, blank until it is chosen (ADR 0202), which a Save leaves out.
  // All contacts is a Segment like any other, with no conditions.
  segmentId: string
  integrationId: string
  body: string
  doc: MessageDoc | null
  text: string
  imageUrl: string
  buttons: TelegramButton[]
  linkPreview: boolean
  unsubscribeButton: string
  linkTracking: boolean
}

type BroadcastFormProps = ResourceFormProps<
  CreateBroadcastInput,
  BroadcastValues,
  SiteBroadcastResource
>

// The editor of the Broadcast's Channel (ADR 0080), which it keeps from its creation.
export function BroadcastForm(props: BroadcastFormProps) {
  const channel = zBroadcastChannel.parse(props.form.values.channel)
  if (channel === 'telegram') {
    return <TelegramBroadcastForm {...props} />
  }
  if (channel === 'sms') {
    return <SmsBroadcastForm {...props} />
  }
  return <EmailBroadcastForm {...props} />
}

// The Segment a Broadcast goes to. It has no default: a draft is made before its audience is
// chosen (ADR 0202), and Send and Schedule refuse it until it is, which `missing` shows under the
// field.
function AudienceSelect({
  form,
  segments,
  missing,
}: {
  form: BroadcastFormProps['form']
  segments: SiteSegmentResource[] | undefined
  missing: boolean
}) {
  const { t } = useTranslation()
  const { workspaceId } = workspaceRoute.useParams()
  return (
    <Select
      label={t(($) => $.broadcasts.audience.label)}
      placeholder={t(($) => $.broadcasts.audience.placeholder)}
      description={
        <>
          {t(($) => $.broadcasts.audience.description)}{' '}
          <AnchorLink size="xs" to={newSegmentRoute.to} params={{ workspaceId }}>
            {t(($) => $.broadcasts.audience.create)}
          </AnchorLink>
        </>
      }
      data={(segments ?? []).map((s) => ({ value: s.id, label: s.name }))}
      allowDeselect={false}
      // The form's props (blur validation, the error, the path Save focuses on an error), with the
      // blank value mapped to and from the picker's null below.
      {...form.getInputProps('segmentId')}
      {...(missing ? { error: t(($) => $.broadcasts.audience.missing) } : {})}
      value={form.values.segmentId || null}
      onChange={(next) => {
        form.setFieldValue('segmentId', next ?? '')
      }}
    />
  )
}

// A row of the checklist: what it is, what it holds now, and the fields it opens to. `fields` are
// the form's paths in it: an error on one marks the row and opens it.
interface ChecklistRow {
  value: string
  label: string
  summary: ReactNode
  done: boolean
  warn?: boolean
  fields: string[]
  panel: ReactNode
}

// A row's state at its left (docs/standards/ui.md, "Checklists"): light, so the list does not
// shout; only an error is filled.
// With an error, the row says it in place of what it holds.
function CheckRow({ row, error }: { row: ChecklistRow; error: ReactNode }) {
  let color = 'gray'
  let icon: ReactNode = null
  // What the row holds is dimmed until it is filled in.
  let tone: string | undefined = row.done ? undefined : 'dimmed'
  if (error) {
    color = 'red'
    tone = 'red'
    icon = <IconExclamationMark size={12} />
  } else if (row.done) {
    color = row.warn ? 'orange' : 'teal'
    icon = row.warn ? <IconAlertTriangle size={12} /> : <IconCheck size={12} />
  }
  return (
    <Group wrap="nowrap" gap="sm">
      <ThemeIcon size="sm" radius="xl" color={color} variant={error ? 'filled' : 'light'}>
        {icon}
      </ThemeIcon>
      <Text fw={600} w={70}>
        {row.label}
      </Text>
      <Text size="sm" truncate {...(tone ? { c: tone } : {})}>
        {error ?? row.summary}
      </Text>
    </Group>
  )
}

// What every Channel's editor shares (docs/standards/ui.md, "Editors"): a checklist of what the
// Broadcast is, one row open at a time (its name, who it goes to, who it is from, the Channel's own
// rows, and when a draft goes out), then the message. Save is in the row of actions under it, and
// submits this form by its id. On a Channel other than email the Send cap counts the
// recipients the Integration reaches, which is narrower than the Segment's match.
function BroadcastShell({
  form,
  onSubmit,
  stored,
  channel,
  note,
  notice,
  from,
  rows,
  children,
}: BroadcastFormProps & {
  channel: BroadcastChannel
  note: string
  notice?: ReactNode
  from: Pick<ChecklistRow, 'summary' | 'warn' | 'fields' | 'panel'>
  rows?: ChecklistRow[]
  children: ReactNode
}) {
  const { t } = useTranslation()
  const { formatDateTime } = useFormat()
  const { workspaceId } = workspaceRoute.useParams()
  const checklist = useBroadcastChecklist()
  const { time, setTime, timeMissing, setTimeMissing, audienceMissing } = checklist
  const { name, segmentId, integrationId } = form.values

  const segments = useQuery(
    siteSegmentsListOptions({
      path: { workspaceId },
      query: { pageSize: maxPageSize(zSiteSegmentsListQuery) },
    }),
  ).data?.items

  // Send found no audience, and none is chosen since.
  const audienceUnchosen = audienceMissing && segmentId === ''
  const audience = segments?.find((s) => s.id === segmentId)?.name

  const sendSummary = () => {
    if (time.mode === 'now') {
      return t(($) => $.broadcasts.checklist.sendNow)
    }
    return time.at ? formatDateTime(new Date(time.at)) : t(($) => $.broadcasts.checklist.sendAtNone)
  }

  const sendRow: ChecklistRow = {
    value: 'send',
    label: t(($) => $.broadcasts.checklist.send),
    summary: sendSummary(),
    done: time.mode === 'now' || time.at !== '',
    fields: [],
    panel: (
      <Stack gap="xs">
        <SegmentedControl
          value={time.mode}
          onChange={(mode) => {
            setTimeMissing(false)
            setTime({ ...time, mode: mode === 'at' ? 'at' : 'now' })
          }}
          data={[
            { value: 'now', label: t(($) => $.broadcasts.checklist.modeNow) },
            { value: 'at', label: t(($) => $.broadcasts.checklist.modeAt) },
          ]}
        />
        {time.mode === 'at' ? (
          <TextInput
            type="datetime-local"
            label={t(($) => $.broadcasts.scheduleLabel)}
            value={time.at}
            {...(timeMissing ? { error: t(($) => $.broadcasts.checklist.sendAtMissing) } : {})}
            onChange={(e) => {
              setTimeMissing(false)
              setTime({ ...time, at: e.currentTarget.value })
            }}
          />
        ) : null}
      </Stack>
    ),
  }

  const checklistRows: ChecklistRow[] = [
    {
      value: 'name',
      label: t(($) => $.broadcasts.checklist.name),
      summary: name || t(($) => $.broadcasts.nameDescription),
      done: name.trim() !== '',
      fields: ['name'],
      panel: (
        <TextInput
          label={t(($) => $.broadcasts.nameLabel)}
          description={t(($) => $.broadcasts.nameDescription)}
          required
          {...form.getInputProps('name')}
        />
      ),
    },
    {
      value: 'to',
      label: t(($) => $.broadcasts.checklist.to),
      summary: audience ?? t(($) => $.broadcasts.audience.placeholder),
      done: audience !== undefined,
      fields: ['segmentId'],
      panel: (
        <Stack gap="sm">
          <AudienceSelect form={form} segments={segments} missing={audienceUnchosen} />
          <Alert color="blue" variant="light">
            {note}
          </Alert>
          <SendCapWarning
            workspaceId={workspaceId}
            segmentId={segmentId}
            segments={segments}
            {...(channel === 'email' ? {} : { reach: { channel, integrationId } })}
          />
        </Stack>
      ),
    },
    { value: 'from', label: t(($) => $.broadcasts.checklist.from), done: true, ...from },
    ...(rows ?? []),
    // Only a draft goes out from here; a Broadcast past it is followed on its report.
    ...(stored?.status === 'draft' ? [sendRow] : []),
  ]

  // The row's first error, null for a row without one: a field's, or what Send found missing.
  const errorOf = (row: ChecklistRow): ReactNode => {
    const field = row.fields.find((path) => form.errors[path] !== undefined)
    if (field) {
      return form.errors[field]
    }
    if (row.value === 'to' && audienceUnchosen) {
      return t(($) => $.broadcasts.audience.missing)
    }
    if (row.value === 'send' && timeMissing) {
      return t(($) => $.broadcasts.checklist.sendAtMissing)
    }
    return null
  }
  const errorIn = (row: ChecklistRow) => errorOf(row) !== null

  // A field in a closed row is out of sight, so the row of the first error opens when an error
  // appears and on every refused submit, and its field takes the focus the form gave to a hidden
  // one (docs/standards/ui.md, "Forms and validation").
  const firstError = checklistRows.find((row) => errorIn(row))
  // The field to focus once its row has opened: a closed row's field cannot take the focus.
  const [focusNext, setFocusNext] = useState<string | null>(null)
  useDidUpdate(() => {
    if (!firstError) {
      return
    }
    // What Send found missing is no field's error: its row's first field takes the focus.
    const field =
      firstError.fields.find((path) => form.errors[path] !== undefined) ?? firstError.fields[0]
    if (checklist.open === firstError.value) {
      if (field) {
        form.getInputNode(field)?.focus()
      }
      return
    }
    setFocusNext(field ?? null)
    checklist.setOpen(firstError.value)
  }, [firstError?.value, checklist.refused])

  // noValidate: the browser's own check of a required field stops the submit with a bubble on the
  // field, and a field in a closed row is hidden, so the submit would fail without a word. The
  // form's schema checks it instead, and the row opens.
  return (
    <form id={BROADCAST_FORM_ID} noValidate onSubmit={form.onSubmit(onSubmit, checklist.refuse)}>
      <Stack>
        {notice}
        <Accordion variant="contained" value={checklist.open} onChange={checklist.setOpen}>
          {checklistRows.map((row) => (
            <Accordion.Item key={row.value} value={row.value}>
              <Accordion.Control>
                <CheckRow row={row} error={errorOf(row)} />
              </Accordion.Control>
              <Accordion.Panel
                onTransitionEnd={() => {
                  if (focusNext !== null && row.fields.includes(focusNext)) {
                    form.getInputNode(focusNext)?.focus()
                    setFocusNext(null)
                  }
                }}
              >
                {row.panel}
              </Accordion.Panel>
            </Accordion.Item>
          ))}
        </Accordion>
        {children}
      </Stack>
    </form>
  )
}

// The Integration a Broadcast sends and paces through: blank is the Channel's default.
function useIntegration(channel: BroadcastChannel, form: BroadcastFormProps['form']) {
  const { t } = useTranslation()
  const { workspaceId } = workspaceRoute.useParams()
  const integrations = (
    useQuery(siteIntegrationsListOptions({ path: { workspaceId } })).data ?? []
  ).filter((integration) => integration.channel === channel)
  const chosen = integrations.find((i) => i.id === form.values.integrationId)
  return {
    name: chosen?.name ?? t(($) => $.broadcasts.integrationDefault),
    chosen: chosen?.name,
    select: (
      <Select
        label={t(($) => $.broadcasts.integrationLabel)}
        data={[
          { value: '', label: t(($) => $.broadcasts.integrationDefault) },
          ...integrations.map((integration) => ({
            value: integration.id,
            label: integration.name,
          })),
        ]}
        allowDeselect={false}
        {...form.getInputProps('integrationId')}
      />
    ),
  }
}

// A Telegram Broadcast reaches the Segment's Contacts who have a Binding on the bot.
function TelegramBroadcastForm(props: BroadcastFormProps) {
  const { t } = useTranslation()
  const { form } = props
  const integration = useIntegration('telegram', form)
  return (
    <BroadcastShell
      {...props}
      channel="telegram"
      note={t(($) => $.broadcasts.segmentNoteTelegram)}
      from={{ summary: integration.name, fields: ['integrationId'], panel: integration.select }}
    >
      <TelegramContentEditor
        value={{
          text: form.values.text,
          imageUrl: form.values.imageUrl,
          buttons: form.values.buttons,
          linkPreview: form.values.linkPreview,
          unsubscribeButton: form.values.unsubscribeButton,
        }}
        onChange={(next) => {
          form.setFieldValue('text', next.text)
          form.setFieldValue('imageUrl', next.imageUrl)
          form.setFieldValue('buttons', next.buttons)
          form.setFieldValue('linkPreview', next.linkPreview)
          form.setFieldValue('unsubscribeButton', next.unsubscribeButton)
        }}
      />
    </BroadcastShell>
  )
}

// An SMS Broadcast reaches the Segment's Contacts whose phone has an SMS Confirmation and no
// opt-out.
function SmsBroadcastForm(props: BroadcastFormProps) {
  const { t } = useTranslation()
  const { form } = props
  const integration = useIntegration('sms', form)
  return (
    <BroadcastShell
      {...props}
      channel="sms"
      note={t(($) => $.broadcasts.segmentNoteSms)}
      from={{ summary: integration.name, fields: ['integrationId'], panel: integration.select }}
    >
      <SmsContentEditor
        value={{ text: form.values.text, linkTracking: form.values.linkTracking }}
        onChange={(next) => {
          form.setFieldValue('text', next.text)
          form.setFieldValue('linkTracking', next.linkTracking)
        }}
      />
    </BroadcastShell>
  )
}

// The editor of an email Broadcast: its From, subject and message. In an edit it shows the lint's
// warnings of what is stored, which its last save answered.
function EmailBroadcastForm(props: BroadcastFormProps) {
  const { form, stored } = props
  const { t } = useTranslation()
  const { workspaceId } = workspaceRoute.useParams()
  const confirm = useConfirmation()
  const integration = useIntegration('email', form)

  // From is a local part on one of the verified Sending domains (ADR 0010); the server is the
  // source of truth and refuses another. A saved From whose domain lost verification stays
  // visible, marked, so the reason for a hold can be seen.
  const domainsQuery = useQuery(
    siteSendingDomainsListOptions({
      path: { workspaceId },
      query: { pageSize: maxPageSize(zSiteSendingDomainsListQuery) },
    }),
  )
  const verifiedDomains = (domainsQuery.data?.items ?? [])
    .filter((d) => d.verified)
    .map((d) => d.domain)
  const { local: fromLocal, domain: savedDomain } = splitEmail(form.values.fromEmail)
  const [chosenDomain, setChosenDomain] = useState('')
  const fromDomain = savedDomain || chosenDomain || (verifiedDomains[0] ?? '')
  const unverified = savedDomain !== '' && !verifiedDomains.includes(savedDomain)
  const domainOptions = [
    ...verifiedDomains.map((domain) => ({ value: domain, label: domain })),
    ...(unverified
      ? [
          {
            value: savedDomain,
            label: t(($) => $.broadcasts.fromNotVerified, { domain: savedDomain }),
          },
        ]
      : []),
  ]
  // An empty local part is an empty From: the Integration's default.
  const setFrom = (local: string, domain: string) => {
    setChosenDomain(domain)
    form.setFieldValue('fromEmail', joinEmail(local, domain))
  }
  const { fromName, fromEmail, subject } = form.values
  // Who it is from, as an inbox shows it; without a From, whose default it takes.
  const fromSummary = () => {
    if (fromEmail) {
      return fromName ? `${fromName} <${fromEmail}>` : fromEmail
    }
    if (integration.chosen) {
      return t(($) => $.broadcasts.checklist.fromIntegration, { integration: integration.chosen })
    }
    return t(($) => $.broadcasts.checklist.fromDefault)
  }

  const templates =
    useQuery(
      siteTemplatesListOptions({
        path: { workspaceId },
        query: { pageSize: maxPageSize(zSiteTemplatesListQuery) },
      }),
    ).data?.items ?? []

  // The editor reads its content once when it mounts, so a copied Template remounts it.
  const [editorKey, setEditorKey] = useState(0)

  // A copy, never a reference (ADR 0003): the Template's subject, document and body are written
  // into the form, and editing the Template afterwards changes nothing here. It replaces what is
  // written, so a message that has content asks first.
  const applyTemplate = (id: string) => {
    const tpl = templates.find((x) => x.id === id)
    if (!tpl) {
      return
    }
    const apply = () => {
      if (tpl.subject) {
        form.setFieldValue('subject', tpl.subject)
      }
      form.setFieldValue('body', tpl.body)
      form.setFieldValue('doc', tpl.doc ?? null)
      setEditorKey((key) => key + 1)
    }
    if (form.values.body === '' && form.values.doc === null) {
      apply()
      return
    }
    confirm({
      title: t(($) => $.broadcasts.templateReplace.title),
      description: t(($) => $.broadcasts.templateReplace.description, { template: tpl.name }),
      confirmLabel: t(($) => $.broadcasts.templateReplace.confirm),
      onConfirm: apply,
    })
  }

  const templateMenu =
    templates.length > 0 ? (
      <Menu position="bottom-start">
        <Menu.Target>
          <Button variant="default" size="xs">
            {t(($) => $.broadcasts.useTemplate)}
          </Button>
        </Menu.Target>
        <Menu.Dropdown>
          {templates.map((tpl) => (
            <Menu.Item key={tpl.id} onClick={() => applyTemplate(tpl.id)}>
              {tpl.name}
            </Menu.Item>
          ))}
        </Menu.Dropdown>
      </Menu>
    ) : null

  return (
    <BroadcastShell
      {...props}
      channel="email"
      note={t(($) => $.broadcasts.segmentNote)}
      notice={<PostalAddressNotice workspaceId={workspaceId} />}
      from={{
        summary: fromSummary(),
        warn: unverified || (domainsQuery.isSuccess && verifiedDomains.length === 0),
        fields: ['fromName', 'fromEmail', 'integrationId'],
        panel: (
          <Stack gap="sm">
            <Group grow align="flex-start">
              <TextInput
                label={t(($) => $.broadcasts.fromNameLabel)}
                {...form.getInputProps('fromName')}
              />
              <TextInput
                label={t(($) => $.broadcasts.fromEmailLabel)}
                value={fromLocal}
                disabled={domainOptions.length === 0}
                onChange={(e) => setFrom(e.currentTarget.value.trim(), fromDomain)}
                error={form.errors.fromEmail}
              />
              <Select
                label={t(($) => $.broadcasts.fromDomainLabel)}
                data={domainOptions}
                value={fromDomain}
                disabled={domainOptions.length === 0}
                allowDeselect={false}
                onChange={(domain) => setFrom(fromLocal, domain ?? '')}
              />
            </Group>
            {domainsQuery.isSuccess && verifiedDomains.length === 0 ? (
              <Alert color="blue" variant="light">
                {t(($) => $.broadcasts.fromNoDomain)}{' '}
                <AnchorLink to={emailRoute.to} params={{ workspaceId }}>
                  {t(($) => $.broadcasts.fromNoDomainLink)}
                </AnchorLink>
              </Alert>
            ) : null}
            {integration.select}
          </Stack>
        ),
      }}
      rows={[
        {
          value: 'subject',
          label: t(($) => $.broadcasts.checklist.subject),
          summary: subject || t(($) => $.broadcasts.checklist.subjectEmpty),
          done: subject.trim() !== '',
          fields: ['subject'],
          panel: (
            <TextInput
              label={t(($) => $.broadcasts.subjectLabel)}
              {...form.getInputProps('subject')}
            />
          ),
        },
      ]}
    >
      <MessageEditor
        key={editorKey}
        actions={templateMenu}
        doc={form.values.doc}
        body={form.values.body}
        onChange={(edit) => {
          if ('doc' in edit) {
            form.setFieldValue('doc', edit.doc)
          } else {
            form.setFieldValue('doc', null)
            form.setFieldValue('body', edit.body)
          }
        }}
      />
      <LintWarnings warnings={stored?.warnings} />
    </BroadcastShell>
  )
}
