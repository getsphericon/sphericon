import { Accordion, Box, Button, Stack } from '@mantine/core'
import { useSelector } from '@tanstack/react-form'
import { useQuery } from '@tanstack/react-query'
import { noop } from 'es-toolkit'
import type { ReactNode } from 'react'
import { useTranslation } from 'react-i18next'

import { InlineHint } from '../../components/InlineHint.tsx'
import { AnchorLink } from '../../components/RouterLink.tsx'
import { withFieldGroup } from '../../forms/useAppForm.ts'
import { siteSegmentsGetOptions } from '../../generated/site/@tanstack/react-query.gen.ts'
import { useTopicOptions } from '../../hooks/useTopicOptions.ts'
import { Route as workspaceRoute } from '../../routes/workspaces/$workspaceId/route.tsx'
import { Route as newSegmentRoute } from '../../routes/workspaces/$workspaceId/segments/new.tsx'
import { hasErrorStatus } from '../../utils/apiErrors.ts'
import { isOneOf } from '../../utils/oneOf.ts'
import { AudienceChoices } from './AudienceChoices.tsx'
import type { BroadcastValues } from './broadcastValues.ts'
import { CheckRow } from './Checklist.tsx'
import type { ChecklistRow } from './Checklist.tsx'
import { checklistRowIds } from './checklistRows.ts'
import type { ChecklistRowId } from './checklistRows.ts'

// What the edit page hands every Channel's form besides it (withForm's props, typed by these
// examples): the open row, and the Send row of a draft, whose time is Schedule's own form.
export interface ChecklistProps {
  open: ChecklistRowId | null
  onOpen: (row: ChecklistRowId | null) => void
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
  from: Pick<ChecklistRow, 'summary' | 'done' | 'warn' | 'fields' | 'panel'>
  rows?: ChecklistRow[]
  children: ReactNode
}
const shellProps: ShellProps = {
  ...checklistProps,
  note: '',
  from: { summary: null, done: false, fields: [], panel: null },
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

    const selectedSegment = useQuery({
      ...siteSegmentsGetOptions({ path: { workspaceId, segmentId: segmentId ?? '' } }),
      enabled: segmentId !== null,
      retry: false,
    })
    const segment = selectedSegment.data
    const lookupFailed =
      selectedSegment.isError && !hasErrorStatus(selectedSegment.error, [401, 403, 404, 410])
    const unavailable = selectedSegment.isError || Boolean(segment?.archivedAt)
    let audience: string = t(($) => $.broadcasts.audience.placeholder)
    let audienceReady = false
    if (segmentId !== null) {
      if (lookupFailed) {
        audience = t(($) => $.broadcasts.audience.lookupFailed)
      } else if (unavailable) {
        audience = t(($) => $.broadcasts.audience.unavailable)
      } else if (segment?.id === segmentId) {
        audience = segment.name
        audienceReady = true
      } else {
        audience = t(($) => $.broadcasts.audience.loading)
      }
    }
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
        summary: audience,
        done: audienceReady,
        form: group.form,
        fields: [group.getFormFieldName('segmentId'), group.getFormFieldName('topicId')],
        panel: (
          <Stack gap="sm">
            {/* It has no default: a draft is made before its audience is chosen (ADR 0202), and
                Send and Schedule refuse it at this field until it is. */}
            <AudienceChoices
              workspaceId={workspaceId}
              opened={open === 'to'}
              selected={
                segmentId === null
                  ? null
                  : { id: segmentId, label: audience, available: audienceReady }
              }
              render={(props) => (
                <group.AppField name="segmentId">
                  {(field) => (
                    <field.SelectField
                      {...props}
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
                    />
                  )}
                </group.AppField>
              )}
            />
            {lookupFailed && (
              <Button
                variant="default"
                size="compact-sm"
                loading={selectedSegment.isFetching}
                onClick={() => void selectedSegment.refetch()}
              >
                {t(($) => $.broadcasts.audience.retryLookup)}
              </Button>
            )}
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
          onChange={(row) => onOpen(isOneOf(checklistRowIds, row) ? row : null)}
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

// The fields of the shell and of the Integration, as a form at the top level of its values maps them.
export const BASICS = {
  name: 'name',
  segmentId: 'segmentId',
  topicId: 'topicId',
  integrationId: 'integrationId',
} as const
