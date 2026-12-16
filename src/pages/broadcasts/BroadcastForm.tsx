import { Accordion, Box, Stack } from '@mantine/core'
import { useSelector } from '@tanstack/react-form'
import { useQuery } from '@tanstack/react-query'
import { noop } from 'es-toolkit'
import type { ReactNode } from 'react'
import { useTranslation } from 'react-i18next'

import { InlineHint } from '../../components/InlineHint.tsx'
import { AnchorLink } from '../../components/RouterLink.tsx'
import { withFieldGroup } from '../../forms/useAppForm.ts'
import {
  siteIntegrationsListOptions,
  siteSegmentsListOptions,
} from '../../generated/site/@tanstack/react-query.gen.ts'
import type { BroadcastChannel } from '../../generated/site/types.gen.ts'
import { zSiteSegmentsListQuery } from '../../generated/site/zod.gen.ts'
import { Route as workspaceRoute } from '../../routes/workspaces/$workspaceId/route.tsx'
import { Route as newSegmentRoute } from '../../routes/workspaces/$workspaceId/segments/new.tsx'
import { maxPageSize } from '../../utils/bounds.ts'
import { useTopicOptions } from '../automations/useTopicOptions.ts'
import type { BroadcastValues } from './broadcastValues.ts'
import { CheckRow } from './Checklist.tsx'
import type { ChecklistRow } from './Checklist.tsx'

// What the edit page hands every Channel's form besides it (withForm's props, typed by these
// examples): the open row, and the Send row of a draft, whose time is Schedule's own form.
export interface ChecklistProps {
  open: string | null
  onOpen: (row: string | null) => void
  sendRow: ChecklistRow | null
}
export const checklistProps: ChecklistProps = { open: null, onOpen: noop, sendRow: null }

// The fields every Channel's Broadcast holds besides its content, as its form holds them: its name,
// its Segment (null while its audience is not chosen, ADR 0202), its Topic (null for none, ADR 0276)
// and its Integration (null for the Channel's default).
type BroadcastBasics = Pick<BroadcastValues, 'name' | 'segmentId' | 'topicId' | 'integrationId'>
const blankBasics: BroadcastBasics = {
  name: '',
  segmentId: null,
  topicId: null,
  integrationId: null,
}

// What a Channel's editor hands the shell besides its form's fields: the note under the audience,
// a notice above the checklist, its From row, its own rows and its message.
interface ShellProps extends ChecklistProps {
  note: string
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
// is closed, so a refusal the server names a field of lands on it (refusedBy) and its row says
// so. A form renders it with `fields={BASICS}`.
export const BroadcastShell = withFieldGroup({
  defaultValues: blankBasics,
  props: shellProps,
  render: function Render({ group, open, onOpen, sendRow, note, notice, from, rows, children }) {
    const { t } = useTranslation()
    const { workspaceId } = workspaceRoute.useParams()
    const name = useSelector(group.store, (state) => state.values.name)
    const segmentId = useSelector(group.store, (state) => state.values.segmentId)

    const segments = useQuery(
      siteSegmentsListOptions({
        path: { workspaceId },
        query: { pageSize: maxPageSize(zSiteSegmentsListQuery) },
      }),
    ).data?.items
    const audience = segments?.find((s) => s.id === segmentId)?.name
    const topicOptions = useTopicOptions(workspaceId)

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
        fields: [group.getFormFieldName('segmentId'), group.getFormFieldName('topicId')],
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
            {/* The Topic (ADR 0276) only narrows who is reached: a person who left it, or all
                broadcasts, is not sent this one. A server refusal names it here. */}
            <group.AppField name="topicId">
              {(field) => (
                <field.SelectField
                  label={t(($) => $.broadcasts.audience.topicLabel)}
                  placeholder={t(($) => $.broadcasts.audience.topicPlaceholder)}
                  description={t(($) => $.broadcasts.audience.topicDescription)}
                  data={topicOptions}
                  searchable
                  clearable
                />
              )}
            </group.AppField>
            <InlineHint>{note}</InlineHint>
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
          styles={{ label: { paddingBlock: 6 } }}
          value={open}
          onChange={onOpen}
          keepMounted
          keepMountedMode="display-none"
        >
          {checklistRows.map((row) => (
            <Accordion.Item key={row.value} value={row.value}>
              <Accordion.Control px="sm">
                <CheckRow row={row} />
              </Accordion.Control>
              <Accordion.Panel>{row.panel}</Accordion.Panel>
            </Accordion.Item>
          ))}
        </Accordion>
        {/* The message is a section of its own under the checklist, set apart from it as sections
            are, not as close as the checklist's own rows. */}
        <Box mt="md">{children}</Box>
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

// The Integration a Broadcast sends through among those given: the one chosen, else the Channel's
// default.
export function sendingIntegration<T extends { id: string; isDefault: boolean }>(
  integrations: T[],
  integrationId: string | null,
) {
  return integrations.find((i) => (integrationId ? i.id === integrationId : i.isDefault))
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
  topicId: 'topicId',
  integrationId: 'integrationId',
} as const
export const INTEGRATION = { integrationId: 'integrationId' } as const
