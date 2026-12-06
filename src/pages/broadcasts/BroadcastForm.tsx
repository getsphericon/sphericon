import { Accordion, Alert, Stack } from '@mantine/core'
import { useSelector } from '@tanstack/react-form'
import { useQuery } from '@tanstack/react-query'
import { noop } from 'es-toolkit'
import type { ReactNode } from 'react'
import { useTranslation } from 'react-i18next'

import { AnchorLink } from '../../components/RouterLink.tsx'
import { TelegramContentEditor } from '../../components/telegram/TelegramContentEditor.tsx'
import { withFieldGroup, withForm } from '../../forms/useAppForm.ts'
import {
  siteIntegrationsListOptions,
  siteSegmentsListOptions,
} from '../../generated/site/@tanstack/react-query.gen.ts'
import type { BroadcastChannel, LintFinding } from '../../generated/site/types.gen.ts'
import { zSiteSegmentsListQuery, zSiteUpdateBroadcastInput } from '../../generated/site/zod.gen.ts'
import { Route as workspaceRoute } from '../../routes/workspaces/$workspaceId/route.tsx'
import { Route as newSegmentRoute } from '../../routes/workspaces/$workspaceId/segments/new.tsx'
import { maxPageSize } from '../../utils/bounds.ts'
import { blankBroadcast } from './broadcastValues.ts'
import { CheckRow } from './Checklist.tsx'
import type { ChecklistRow } from './Checklist.tsx'
import { SendCapWarning } from './SendCapWarning.tsx'

// What the edit page hands every Channel's form besides it (withForm's props, typed by these
// examples): the open row, and the Send row of a draft, whose time is Schedule's own form.
export interface ChecklistProps {
  open: string | null
  onOpen: (row: string | null) => void
  sendRow: ChecklistRow | null
}
export const checklistProps: ChecklistProps = { open: null, onOpen: noop, sendRow: null }

// And on email, the lint's warnings of the Broadcast as stored.
interface BroadcastFormProps extends ChecklistProps {
  warnings: LintFinding[] | undefined
}
const formProps: BroadcastFormProps = { ...checklistProps, warnings: undefined }

// The fields every Channel's Broadcast holds besides its content, as its form holds them: its name,
// its Segment (null while its audience is not chosen, ADR 0202) and its Integration (null for the
// Channel's default).
interface BroadcastBasics {
  name: string
  segmentId: string | null
  integrationId: string | null
}
const blankBasics: BroadcastBasics = { name: '', segmentId: null, integrationId: null }

// What a Channel's editor hands the shell besides its form's fields: the note under the audience,
// whose recipients the Send cap counts (the Integration's reach on a Channel narrower than the
// Segment's match, none for the match itself), a notice above the checklist, its From row, its own
// rows and its message.
interface ShellProps extends ChecklistProps {
  note: string
  reach?: BroadcastChannel
  notice?: ReactNode
  from: Pick<ChecklistRow, 'summary' | 'warn' | 'fields' | 'panel'>
  rows?: ChecklistRow[]
  children: ReactNode
}
const shellProps: ShellProps = {
  ...checklistProps,
  note: '',
  from: { summary: null, fields: [], panel: null },
  children: null,
}

// What every Channel's editor shares (docs/standards/ui.md, "Editors"; ADR 0210): a checklist of
// what the Broadcast is, one row open at a time (its name, who it goes to, who it is from, the
// Channel's own rows, and when a draft goes out), then the message. Its From row's fields are names
// in the form the group is of. Every row stays mounted while it
// is closed, so a refusal the server names a field of lands on it (showFieldErrors) and its row says
// so. A form renders it with `fields={{ name: 'name', segmentId: 'segmentId', integrationId:
// 'integrationId' }}`.
export const BroadcastShell = withFieldGroup({
  defaultValues: blankBasics,
  props: shellProps,
  render: function Render({
    group,
    open,
    onOpen,
    sendRow,
    note,
    reach,
    notice,
    from,
    rows,
    children,
  }) {
    const { t } = useTranslation()
    const { workspaceId } = workspaceRoute.useParams()
    const name = useSelector(group.store, (state) => state.values.name)
    const segmentId = useSelector(group.store, (state) => state.values.segmentId)
    const integrationId = useSelector(group.store, (state) => state.values.integrationId)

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
        form: group.form,
        fields: [group.getFormFieldName('name')],
        panel: (
          <group.AppField name="name">
            {(field) => (
              <field.TextField
                label={t(($) => $.broadcasts.nameLabel)}
                description={t(($) => $.broadcasts.nameDescription)}
                withAsterisk
              />
            )}
          </group.AppField>
        ),
      },
      {
        value: 'to',
        label: t(($) => $.broadcasts.checklist.to),
        summary: audience ?? t(($) => $.broadcasts.audience.placeholder),
        done: audience !== undefined,
        form: group.form,
        fields: [group.getFormFieldName('segmentId')],
        panel: (
          <Stack gap="sm">
            {/* It has no default: a draft is made before its audience is chosen (ADR 0202), and
                Send and Schedule refuse it at this field until it is. */}
            <group.AppField name="segmentId">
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
            </group.AppField>
            <Alert color="blue" variant="light">
              {note}
            </Alert>
            <SendCapWarning
              workspaceId={workspaceId}
              segmentId={segmentId}
              segments={segments}
              {...(reach === undefined ? {} : { reach: { channel: reach, integrationId } })}
            />
          </Stack>
        ),
      },
      {
        value: 'from',
        label: t(($) => $.broadcasts.checklist.from),
        done: true,
        form: group.form,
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
export function useIntegrations(channel: BroadcastChannel) {
  const { workspaceId } = workspaceRoute.useParams()
  return (useQuery(siteIntegrationsListOptions({ path: { workspaceId } })).data ?? []).filter(
    (integration) => integration.channel === channel,
  )
}

// The name of the Integration chosen among those given, undefined for the Channel's default.
export function chosenIntegration(
  integrations: { id: string; name: string }[],
  integrationId: string | null,
) {
  return integrations.find((i) => i.id === integrationId)?.name
}

// The Integration a Broadcast sends through, among those of its Channel the editor hands it; a
// form renders it with `fields={{ integrationId: 'integrationId' }}`.
const noIntegration: Pick<BroadcastBasics, 'integrationId'> = { integrationId: null }
const integrationProps: { integrations: { id: string; name: string }[] } = { integrations: [] }
export const IntegrationSelect = withFieldGroup({
  defaultValues: noIntegration,
  props: integrationProps,
  render: function Render({ group, integrations }) {
    const { t } = useTranslation()
    return (
      <group.AppField name="integrationId">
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
      </group.AppField>
    )
  },
})

// The fields of the shell and of the Integration, as a form at the top level of its values maps them.
export const BASICS = {
  name: 'name',
  segmentId: 'segmentId',
  integrationId: 'integrationId',
} as const
export const INTEGRATION = { integrationId: 'integrationId' } as const

// A Telegram Broadcast reaches the Segment's Contacts who have a Binding on the bot.
const TelegramBroadcastForm = withForm({
  defaultValues: blankBroadcast,
  validators: { onChange: zSiteUpdateBroadcastInput },
  props: formProps,
  render: function Render({ form, ...props }) {
    const { t } = useTranslation()
    const content = useSelector(form.store, (state) => state.values.content)
    const integrationId = useSelector(form.store, (state) => state.values.integrationId)
    const integrations = useIntegrations('telegram')
    if (content.channel !== 'telegram') {
      return null
    }
    const { channel, ...message } = content
    return (
      <BroadcastShell
        form={form}
        fields={BASICS}
        {...props}
        reach="telegram"
        note={t(($) => $.broadcasts.segmentNoteTelegram)}
        from={{
          summary:
            chosenIntegration(integrations, integrationId) ??
            t(($) => $.broadcasts.integrationDefault),
          fields: ['integrationId'],
          panel: <IntegrationSelect form={form} fields={INTEGRATION} integrations={integrations} />,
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

// The editor of the Broadcast's Channel, which it keeps from its creation (ADR 0080). An SMS or
// email Broadcast is edited on its own page (ADR 0210), never here.
export const BroadcastForm = withForm({
  defaultValues: blankBroadcast,
  validators: { onChange: zSiteUpdateBroadcastInput },
  props: formProps,
  render: function Render({ form, ...props }) {
    const channel = useSelector(form.store, (state) => state.values.content.channel)
    if (channel === 'telegram') {
      return <TelegramBroadcastForm form={form} {...props} />
    }
    return null
  },
})
