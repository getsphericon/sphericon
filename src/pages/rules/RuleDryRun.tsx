import { Alert, Button, List, Popover, Stack, Text } from '@mantine/core'
import { useQuery } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'
import type * as z from 'zod'

import { chosen } from '../../forms/chosen.ts'
import { refusedBy } from '../../forms/refusals.ts'
import type { Refused } from '../../forms/refusals.ts'
import { submitForm } from '../../forms/submitForm.ts'
import { useAppForm } from '../../forms/useAppForm.ts'
import {
  siteEventsListQueryPageSizeMax,
  SiteRulesCreateFiringPreviewBody as zSiteRulesPreviewFiringBody,
} from '../../generated/site-orval/forms.ts'
import { RuleDryRunOutcome } from '../../generated/site-orval/models.ts'
import { getSiteEventsListQueryOptions } from '../../generated/site-orval/site-events/site-events.ts'
import { useSiteRulesCreateFiringPreview } from '../../generated/site-orval/site-rules/site-rules.ts'
import { useEventActionLabel } from '../../hooks/useEventActionLabel.ts'
import { useFormat } from '../../hooks/useFormat.ts'
import { useMutationFeedback } from '../../hooks/useMutationFeedback.ts'

// The try's own small form (ADR 0203): the Event, none picked until the person picks one.
const dryRunSchema = zSiteRulesPreviewFiringBody.extend({
  eventId: chosen(zSiteRulesPreviewFiringBody.shape.eventId),
})
type DryRunValues = z.input<typeof dryRunSchema>

// Tries the saved Rule on one stored Event: whether it would fire and which Actions would run.
// A dry run writes and runs nothing, so it is safe to repeat. It opens from the editor's action
// row as a button, as a Broadcast's test send does (TestSendForm.tsx), and waits while the editor
// holds changes, since it tries the saved Rule. The dropdown stays mounted while closed
// (`keepMounted`), so the picked Event and the last outcome are there when it reopens. The Event is
// a small form of its own: none picked is its schema's error, a refusal of it shows under it, and
// one that names no field is the toast. It sits in the Rule's form, and a form cannot nest (nor
// may its submit reach the Rule's Save through the portal), so its button submits it by hand.
export function RuleDryRun({
  workspaceId,
  ruleId,
  disabled,
}: {
  workspaceId: string
  ruleId: string
  disabled: boolean
}) {
  const actionFeedback = useMutationFeedback()

  const { formatDateTime } = useFormat()
  const { t } = useTranslation()
  const labelOf = useEventActionLabel()
  const start: DryRunValues = { eventId: null }
  const form = useAppForm({
    defaultValues: start,
    validators: {
      onDynamic: dryRunSchema,
      onSubmitAsync: async ({ value, formApi }): Promise<Refused> =>
        refusedBy(formApi, tryOn(value.eventId)),
    },
  })
  const events = useQuery(
    getSiteEventsListQueryOptions(workspaceId, {
      page: 1,
      pageSize: siteEventsListQueryPageSizeMax,
    }),
  )
  const dryRun = useSiteRulesCreateFiringPreview({
    mutation: {
      meta: { invalidates: false },
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.alerts.ruleDryRunErrorTitle),
          form,
        ),
    },
  })
  async function tryOn(eventId: DryRunValues['eventId']) {
    if (eventId !== null) {
      await dryRun.mutateAsync({ workspaceId, ruleId, data: { eventId } })
    }
  }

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
          <form.AppField name="eventId">
            {(f) => (
              <f.SelectField
                label={t(($) => $.rules.dryRunEventLabel)}
                placeholder={t(($) => $.rules.dryRunEventPlaceholder)}
                searchable
                comboboxProps={{ withinPortal: false }}
                data={(events.data?.items ?? []).map((event) => ({
                  value: event.id,
                  label: `${labelOf(event.action)} · ${formatDateTime(event.occurredAt)}`,
                }))}
              />
            )}
          </form.AppField>
          <Button
            variant="default"
            loading={dryRun.isPending}
            onClick={() => void submitForm(form)}
          >
            {t(($) => $.rules.dryRunRun)}
          </Button>
          {dryRun.data ? (
            <Alert
              color={dryRun.data.outcome === RuleDryRunOutcome.would_fire ? 'teal' : 'gray'}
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
