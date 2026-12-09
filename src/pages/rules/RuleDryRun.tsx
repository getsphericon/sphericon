import { Alert, Button, List, Popover, Select, Stack, Text } from '@mantine/core'
import { useMutation, useQuery } from '@tanstack/react-query'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'

import { ApiErrorAlert } from '../../components/ApiErrorAlert.tsx'
import {
  siteEventsListOptions,
  siteRulesDryRunMutation,
} from '../../generated/site/@tanstack/react-query.gen.ts'
import { RuleDryRunOutcome } from '../../generated/site/types.gen.ts'
import { zSiteEventsListQuery } from '../../generated/site/zod.gen.ts'
import { useEventActionLabel } from '../../hooks/useEventActionLabel.ts'
import { useFormat } from '../../hooks/useFormat.ts'
import { maxPageSize } from '../../utils/bounds.ts'

// Tries the saved Rule on one stored Event: whether it would fire and which Actions would run.
// A dry run writes and runs nothing, so it is safe to repeat. It opens from the editor's action
// row as a button, as a Broadcast's test send does (TestSendForm.tsx), and waits while the editor
// holds changes, since it tries the saved Rule. The dropdown stays mounted while closed
// (`keepMounted`), so the picked Event and the last outcome are there when it reopens.
export function RuleDryRun({
  workspaceId,
  ruleId,
  disabled,
}: {
  workspaceId: string
  ruleId: string
  disabled: boolean
}) {
  const { formatDateTime } = useFormat()
  const { t } = useTranslation()
  const labelOf = useEventActionLabel()
  const [eventId, setEventId] = useState<string | null>(null)
  const events = useQuery(
    siteEventsListOptions({
      path: { workspaceId },
      query: { page: 1, pageSize: maxPageSize(zSiteEventsListQuery) },
    }),
  )
  const dryRun = useMutation({ ...siteRulesDryRunMutation(), meta: { invalidates: false } })

  return (
    <Popover position="top-start" width={420} trapFocus keepMounted>
      <Popover.Target>
        <Button variant="default" disabled={disabled}>
          {t(($) => $.rules.dryRunTitle)}
        </Button>
      </Popover.Target>
      <Popover.Dropdown>
        <Stack>
          <Text size="sm" c="dimmed">
            {t(($) => $.rules.dryRunHint)}
          </Text>
          {/* A Select in a Popover keeps its options in place: in a portal, a pick would be a
              click outside the Popover, which closes it (Mantine's "Inside Popover"). */}
          <Select
            label={t(($) => $.rules.dryRunEventLabel)}
            placeholder={t(($) => $.rules.dryRunEventPlaceholder)}
            searchable
            comboboxProps={{ withinPortal: false }}
            data={(events.data?.items ?? []).map((event) => ({
              value: event.id,
              label: `${labelOf(event.action)} · ${formatDateTime(event.createdAt)}`,
            }))}
            value={eventId}
            onChange={setEventId}
          />
          <Button
            variant="default"
            disabled={eventId === null}
            loading={dryRun.isPending}
            onClick={() => {
              if (eventId !== null) {
                dryRun.mutate({ path: { workspaceId, id: ruleId }, body: { eventId } })
              }
            }}
          >
            {t(($) => $.rules.dryRunRun)}
          </Button>
          {dryRun.isError ? (
            <ApiErrorAlert error={dryRun.error} title={t(($) => $.alerts.ruleDryRunErrorTitle)} />
          ) : null}
          {dryRun.data ? (
            <Alert
              color={dryRun.data.outcome === RuleDryRunOutcome.WOULD_FIRE ? 'teal' : 'gray'}
              title={t(($) => $.rules.dryRunOutcome[dryRun.data.outcome])}
            >
              {dryRun.data.actions.length > 0 ? (
                <List size="sm">
                  {dryRun.data.actions.map((action, index) => (
                    // oxlint-disable-next-line react/no-array-index-key -- the actions are only read, in the server's order, and two may be alike
                    <List.Item key={index}>{action.summary}</List.Item>
                  ))}
                </List>
              ) : null}
            </Alert>
          ) : null}
        </Stack>
      </Popover.Dropdown>
    </Popover>
  )
}
