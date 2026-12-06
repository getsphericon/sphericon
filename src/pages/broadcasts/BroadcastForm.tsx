import { Accordion, Alert, Button, Group, Menu, Select, Stack, TextInput } from '@mantine/core'
import { useSelector } from '@tanstack/react-form'
import { useQuery, useQueryClient } from '@tanstack/react-query'
import { noop } from 'es-toolkit'
import { useState } from 'react'
import type { ReactNode } from 'react'
import { useTranslation } from 'react-i18next'

import { LintWarnings } from '../../components/LintWarnings.tsx'
import { MessageEditor } from '../../components/MessageEditor.tsx'
import { PostalAddressNotice } from '../../components/PostalAddressNotice.tsx'
import { AnchorLink } from '../../components/RouterLink.tsx'
import { SmsContentEditor } from '../../components/sms/SmsContentEditor.tsx'
import { TelegramContentEditor } from '../../components/telegram/TelegramContentEditor.tsx'
import { shownError } from '../../forms/fieldState.ts'
import { withForm } from '../../forms/useAppForm.ts'
import {
  siteIntegrationsListOptions,
  siteSegmentsListOptions,
  siteSendingDomainsListOptions,
  siteTemplatesGetOptions,
  siteTemplatesListOptions,
} from '../../generated/site/@tanstack/react-query.gen.ts'
import type { BroadcastChannel, LintFinding } from '../../generated/site/types.gen.ts'
import {
  zSiteSegmentsListQuery,
  zSiteSendingDomainsListQuery,
  zSiteTemplatesListQuery,
  zSiteUpdateBroadcastInput,
} from '../../generated/site/zod.gen.ts'
import { useConfirmation } from '../../hooks/useConfirmation.tsx'
import { useResourceMutation } from '../../hooks/useResourceMutation.ts'
import { Route as workspaceRoute } from '../../routes/workspaces/$workspaceId/route.tsx'
import { Route as newSegmentRoute } from '../../routes/workspaces/$workspaceId/segments/new.tsx'
import { Route as emailRoute } from '../../routes/workspaces/$workspaceId/settings/channels/email.tsx'
import { maxPageSize } from '../../utils/bounds.ts'
import { joinEmail, splitEmail } from '../../utils/emailAddress.ts'
import { blankBroadcast } from './broadcastValues.ts'
import { CheckRow } from './Checklist.tsx'
import type { ChecklistRow } from './Checklist.tsx'
import { SendCapWarning } from './SendCapWarning.tsx'

// What the edit page hands the form besides it (withForm's props, typed by these examples): the
// lint's warnings of the Broadcast as stored, the open row, and the Send row of a draft, whose time
// is Schedule's own form.
interface BroadcastFormProps {
  warnings: LintFinding[] | undefined
  open: string | null
  onOpen: (row: string | null) => void
  sendRow: ChecklistRow | null
}
const formProps: BroadcastFormProps = {
  warnings: undefined,
  open: null,
  onOpen: noop,
  sendRow: null,
}

// What a Channel's editor hands the shell: its Channel, the note under the audience, a notice above
// the checklist, its From row, its own rows and its message.
interface ShellProps extends BroadcastFormProps {
  channel: BroadcastChannel
  note: string
  notice?: ReactNode
  from: Pick<ChecklistRow, 'summary' | 'warn' | 'fields' | 'panel'>
  rows?: ChecklistRow[]
  children: ReactNode
}
const shellProps: ShellProps = {
  ...formProps,
  channel: 'email',
  note: '',
  from: { summary: null, fields: [], panel: null },
  children: null,
}

// IntegrationSelect's: the Channel whose Integrations it offers.
const integrationProps: { channel: BroadcastChannel } = { channel: 'email' }

// What every Channel's editor shares (docs/standards/ui.md, "Editors"): a checklist of what the
// Broadcast is, one row open at a time (its name, who it goes to, who it is from, the Channel's own
// rows, and when a draft goes out), then the message. Every row stays mounted while it is closed,
// so a refusal the server names a field of lands on it (showFieldErrors) and its row says so. On a
// Channel other than email the Send cap counts the recipients the Integration reaches, which is
// narrower than the Segment's match.
const BroadcastShell = withForm({
  defaultValues: blankBroadcast,
  validators: { onChange: zSiteUpdateBroadcastInput },
  props: shellProps,
  render: function Render({
    form,
    open,
    onOpen,
    sendRow,
    channel,
    note,
    notice,
    from,
    rows,
    children,
  }) {
    const { t } = useTranslation()
    const { workspaceId } = workspaceRoute.useParams()
    const name = useSelector(form.store, (state) => state.values.name)
    const segmentId = useSelector(form.store, (state) => state.values.segmentId)
    const integrationId = useSelector(form.store, (state) => state.values.integrationId)

    const segments = useQuery(
      siteSegmentsListOptions({
        path: { workspaceId },
        query: { pageSize: maxPageSize(zSiteSegmentsListQuery) },
      }),
    ).data?.items
    const audience = segments?.find((s) => s.id === segmentId)?.name

    const checklistRows: ChecklistRow[] = [
      {
        value: 'name',
        label: t(($) => $.broadcasts.checklist.name),
        summary: name || t(($) => $.broadcasts.nameDescription),
        done: name.trim() !== '',
        form,
        fields: ['name'],
        panel: (
          <form.AppField name="name">
            {(field) => (
              <field.TextField
                label={t(($) => $.broadcasts.nameLabel)}
                description={t(($) => $.broadcasts.nameDescription)}
                withAsterisk
              />
            )}
          </form.AppField>
        ),
      },
      {
        value: 'to',
        label: t(($) => $.broadcasts.checklist.to),
        summary: audience ?? t(($) => $.broadcasts.audience.placeholder),
        done: audience !== undefined,
        form,
        fields: ['segmentId'],
        panel: (
          <Stack gap="sm">
            {/* It has no default: a draft is made before its audience is chosen (ADR 0202), and
                Send and Schedule refuse it at this field until it is. */}
            <form.AppField name="segmentId">
              {(field) => (
                <field.SelectField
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
                />
              )}
            </form.AppField>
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
      {
        value: 'from',
        label: t(($) => $.broadcasts.checklist.from),
        done: true,
        form,
        ...from,
      },
      ...(rows ?? []),
      ...(sendRow ? [sendRow] : []),
    ]

    return (
      <Stack>
        {notice}
        {/* A closed row is hidden, not unmounted, so its fields take the server's refusals. */}
        <Accordion
          variant="contained"
          value={open}
          onChange={onOpen}
          keepMounted
          keepMountedMode="display-none"
        >
          {checklistRows.map((row) => (
            <Accordion.Item key={row.value} value={row.value}>
              <Accordion.Control>
                <CheckRow row={row} />
              </Accordion.Control>
              <Accordion.Panel>{row.panel}</Accordion.Panel>
            </Accordion.Item>
          ))}
        </Accordion>
        {children}
      </Stack>
    )
  },
})

// The Integrations of the Channel a Broadcast may send and pace through: none chosen is the
// Channel's default.
function useIntegrations(channel: BroadcastChannel) {
  const { workspaceId } = workspaceRoute.useParams()
  return (useQuery(siteIntegrationsListOptions({ path: { workspaceId } })).data ?? []).filter(
    (integration) => integration.channel === channel,
  )
}

// The Integration a Broadcast sends through, among those of its Channel.
const IntegrationSelect = withForm({
  defaultValues: blankBroadcast,
  validators: { onChange: zSiteUpdateBroadcastInput },
  props: integrationProps,
  render: function Render({ form, channel }) {
    const { t } = useTranslation()
    const integrations = useIntegrations(channel)
    return (
      <form.AppField name="integrationId">
        {(field) => (
          <field.SelectField
            label={t(($) => $.broadcasts.integrationLabel)}
            placeholder={t(($) => $.broadcasts.integrationDefault)}
            data={integrations.map((integration) => ({
              value: integration.id,
              label: integration.name,
            }))}
            clearable
          />
        )}
      </form.AppField>
    )
  },
})

// The name of the Integration chosen, undefined for the Channel's default.
function useChosenIntegration(channel: BroadcastChannel, integrationId: string | null) {
  return useIntegrations(channel).find((i) => i.id === integrationId)?.name
}

// A Telegram Broadcast reaches the Segment's Contacts who have a Binding on the bot.
const TelegramBroadcastForm = withForm({
  defaultValues: blankBroadcast,
  validators: { onChange: zSiteUpdateBroadcastInput },
  props: formProps,
  render: function Render({ form, ...props }) {
    const { t } = useTranslation()
    const content = useSelector(form.store, (state) => state.values.content)
    const integrationId = useSelector(form.store, (state) => state.values.integrationId)
    const chosen = useChosenIntegration('telegram', integrationId)
    if (content.channel !== 'telegram') {
      return null
    }
    const { channel, ...message } = content
    return (
      <BroadcastShell
        form={form}
        {...props}
        channel="telegram"
        note={t(($) => $.broadcasts.segmentNoteTelegram)}
        from={{
          summary: chosen ?? t(($) => $.broadcasts.integrationDefault),
          fields: ['integrationId'],
          panel: <IntegrationSelect form={form} channel="telegram" />,
        }}
      >
        <TelegramContentEditor
          value={message}
          onChange={(next) => form.setFieldValue('content', { channel, ...next })}
        />
      </BroadcastShell>
    )
  },
})

// An SMS Broadcast reaches the Segment's Contacts whose phone has an SMS Confirmation and no
// opt-out.
const SmsBroadcastForm = withForm({
  defaultValues: blankBroadcast,
  validators: { onChange: zSiteUpdateBroadcastInput },
  props: formProps,
  render: function Render({ form, ...props }) {
    const { t } = useTranslation()
    const content = useSelector(form.store, (state) => state.values.content)
    const integrationId = useSelector(form.store, (state) => state.values.integrationId)
    const chosen = useChosenIntegration('sms', integrationId)
    if (content.channel !== 'sms') {
      return null
    }
    const { channel, ...message } = content
    return (
      <BroadcastShell
        form={form}
        {...props}
        channel="sms"
        note={t(($) => $.broadcasts.segmentNoteSms)}
        from={{
          summary: chosen ?? t(($) => $.broadcasts.integrationDefault),
          fields: ['integrationId'],
          panel: <IntegrationSelect form={form} channel="sms" />,
        }}
      >
        <SmsContentEditor
          value={message}
          onChange={(next) => form.setFieldValue('content', { channel, ...next })}
        />
      </BroadcastShell>
    )
  },
})

// The From's address, shown as its local part beside a domain picked from the verified Sending
// domains (ADR 0010): a widget's own shape. The field is the address as the contract writes it,
// which the server trims and checks; a saved From whose domain lost verification stays visible,
// marked, so the reason for a hold can be seen.
const FromAddress = withForm({
  defaultValues: blankBroadcast,
  validators: { onChange: zSiteUpdateBroadcastInput },
  props: { verifiedDomains: [] as string[] },
  render: function Render({ form, verifiedDomains }) {
    const { t } = useTranslation()
    // The domain picked while no local part is typed, which the address cannot hold yet.
    const [chosenDomain, setChosenDomain] = useState('')
    return (
      <form.Field name="content.fromEmail">
        {(field) => {
          const { local, domain: savedDomain } = splitEmail(field.state.value)
          const domain = savedDomain || chosenDomain || (verifiedDomains[0] ?? '')
          const unverified = savedDomain !== '' && !verifiedDomains.includes(savedDomain)
          const options = [
            ...verifiedDomains.map((d) => ({ value: d, label: d })),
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
          const setFrom = (nextLocal: string, nextDomain: string) => {
            setChosenDomain(nextDomain)
            field.handleChange(joinEmail(nextLocal, nextDomain))
          }
          return (
            <>
              <TextInput
                label={t(($) => $.broadcasts.fromEmailLabel)}
                name={field.name}
                disabled={options.length === 0}
                value={local}
                onChange={(event) => setFrom(event.currentTarget.value, domain)}
                onBlur={field.handleBlur}
                error={shownError(field.state.meta)}
              />
              <Select
                label={t(($) => $.broadcasts.fromDomainLabel)}
                data={options}
                value={domain}
                disabled={options.length === 0}
                allowDeselect={false}
                onChange={(next) => setFrom(local, next ?? '')}
              />
            </>
          )
        }}
      </form.Field>
    )
  },
})

// The editor of an email Broadcast: its From, subject and message, and the lint's warnings of what
// is stored.
const EmailBroadcastForm = withForm({
  defaultValues: blankBroadcast,
  validators: { onChange: zSiteUpdateBroadcastInput },
  props: formProps,
  render: function Render({ form, ...props }) {
    const { t } = useTranslation()
    const { workspaceId } = workspaceRoute.useParams()
    const confirm = useConfirmation()
    const queryClient = useQueryClient()
    const content = useSelector(form.store, (state) => state.values.content)
    const integrationId = useSelector(form.store, (state) => state.values.integrationId)
    const chosen = useChosenIntegration('email', integrationId)

    const domainsQuery = useQuery(
      siteSendingDomainsListOptions({
        path: { workspaceId },
        query: { pageSize: maxPageSize(zSiteSendingDomainsListQuery) },
      }),
    )
    const verifiedDomains = (domainsQuery.data?.items ?? [])
      .filter((d) => d.verified)
      .map((d) => d.domain)
    const noDomain = domainsQuery.isSuccess && verifiedDomains.length === 0

    const templates =
      useQuery(
        siteTemplatesListOptions({
          path: { workspaceId },
          query: { pageSize: maxPageSize(zSiteTemplatesListQuery) },
        }),
      ).data?.items ?? []

    // A copy, never a reference (ADR 0003): the Template as it is stored now is read, and its
    // subject, document and body are written into the form; editing the Template afterwards changes
    // nothing here. The editor reads its message once when it mounts: the copy's answer mounts it
    // again (its key below).
    const copy = useResourceMutation({
      mutation: {
        mutationFn: async (id: string) =>
          queryClient.query({
            ...siteTemplatesGetOptions({ path: { workspaceId, id } }),
            staleTime: 0,
          }),
      },
      invalidate: false,
      errorTitle: t(($) => $.alerts.templateLoadErrorTitle),
      onDone: (tpl) => {
        const current = form.getFieldValue('content')
        if (current.channel === 'email') {
          form.setFieldValue('content', {
            ...current,
            ...(tpl.subject && { subject: tpl.subject }),
            body: tpl.body,
            doc: tpl.doc,
          })
        }
      },
    })

    if (content.channel !== 'email') {
      return null
    }
    const { fromName, fromEmail, subject } = content
    const savedDomain = splitEmail(fromEmail).domain

    // It replaces what is written, so a message that has content asks first.
    const applyTemplate = (id: string, name: string) => {
      if (content.body === '' && content.doc === null) {
        copy.mutate(id)
        return
      }
      confirm({
        title: t(($) => $.broadcasts.templateReplace.title),
        description: t(($) => $.broadcasts.templateReplace.description, { template: name }),
        confirmLabel: t(($) => $.broadcasts.templateReplace.confirm),
        destructive: true,
        onConfirm: () => copy.mutate(id),
      })
    }

    // Who it is from, as an inbox shows it; without a From, whose default it takes.
    const fromSummary = () => {
      if (fromEmail) {
        return fromName ? `${fromName} <${fromEmail}>` : fromEmail
      }
      if (chosen) {
        return t(($) => $.broadcasts.checklist.fromIntegration, { integration: chosen })
      }
      return t(($) => $.broadcasts.checklist.fromDefault)
    }

    const templateMenu =
      templates.length > 0 ? (
        <Menu position="bottom-start">
          <Menu.Target>
            <Button variant="default" size="xs" loading={copy.isPending}>
              {t(($) => $.broadcasts.useTemplate)}
            </Button>
          </Menu.Target>
          <Menu.Dropdown>
            {templates.map((tpl) => (
              <Menu.Item key={tpl.id} onClick={() => applyTemplate(tpl.id, tpl.name)}>
                {tpl.name}
              </Menu.Item>
            ))}
          </Menu.Dropdown>
        </Menu>
      ) : null

    return (
      <BroadcastShell
        form={form}
        {...props}
        channel="email"
        note={t(($) => $.broadcasts.segmentNote)}
        notice={<PostalAddressNotice workspaceId={workspaceId} />}
        from={{
          summary: fromSummary(),
          warn: (savedDomain !== '' && !verifiedDomains.includes(savedDomain)) || noDomain,
          fields: ['content.fromName', 'content.fromEmail', 'integrationId'],
          panel: (
            <Stack gap="sm">
              <Group grow align="flex-start">
                <form.AppField name="content.fromName">
                  {(field) => <field.TextField label={t(($) => $.broadcasts.fromNameLabel)} />}
                </form.AppField>
                <FromAddress form={form} verifiedDomains={verifiedDomains} />
              </Group>
              {noDomain ? (
                <Alert color="blue" variant="light">
                  {t(($) => $.broadcasts.fromNoDomain)}{' '}
                  <AnchorLink to={emailRoute.to} params={{ workspaceId }}>
                    {t(($) => $.broadcasts.fromNoDomainLink)}
                  </AnchorLink>
                </Alert>
              ) : null}
              <IntegrationSelect form={form} channel="email" />
            </Stack>
          ),
        }}
        rows={[
          {
            value: 'subject',
            label: t(($) => $.broadcasts.checklist.subject),
            summary: subject || t(($) => $.broadcasts.checklist.subjectEmpty),
            done: subject.trim() !== '',
            form,
            fields: ['content.subject'],
            panel: (
              <form.AppField name="content.subject">
                {(field) => <field.TextField label={t(($) => $.broadcasts.subjectLabel)} />}
              </form.AppField>
            ),
          },
        ]}
      >
        <MessageEditor
          key={copy.data === undefined ? 'read' : copy.submittedAt}
          actions={templateMenu}
          doc={content.doc}
          body={content.body}
          // A message written in the email editor is its document, from which the server renders
          // the body; one written as HTML is its body, with no document.
          onChange={(edit) =>
            form.setFieldValue('content', {
              ...content,
              ...('doc' in edit ? { doc: edit.doc } : { doc: null, body: edit.body }),
            })
          }
        />
        <LintWarnings warnings={props.warnings} />
      </BroadcastShell>
    )
  },
})

// The editor of the Broadcast's Channel, which it keeps from its creation (ADR 0080).
export const BroadcastForm = withForm({
  defaultValues: blankBroadcast,
  validators: { onChange: zSiteUpdateBroadcastInput },
  props: formProps,
  render: function Render({ form, ...props }) {
    const channel = useSelector(form.store, (state) => state.values.content.channel)
    if (channel === 'telegram') {
      return <TelegramBroadcastForm form={form} {...props} />
    }
    if (channel === 'sms') {
      return <SmsBroadcastForm form={form} {...props} />
    }
    return <EmailBroadcastForm form={form} {...props} />
  },
})
