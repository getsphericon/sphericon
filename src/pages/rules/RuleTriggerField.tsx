import { Accordion, MultiSelect, Stack, TagsInput } from '@mantine/core'
import { useSuspenseQuery } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'

import { emptyGroup, testsNothing } from '../../components/conditions/condition.ts'
import type { ConditionDraft } from '../../components/conditions/condition.ts'
import { EventFilterBuilder } from '../../components/conditions/ConditionBuilder.tsx'
import { EventActionOption } from '../../components/EventActionName.tsx'
import { QueryBoundary } from '../../components/QueryBoundary.tsx'
import { BlockSkeleton } from '../../components/Skeletons.tsx'
import { refusalsUnder } from '../../forms/refusals.ts'
import { useBoundField } from '../../forms/useBoundField.ts'
import { useRefusals } from '../../forms/useRefusals.ts'
import { RuleTriggerAction } from '../../generated/site-orval/models.ts'
import type { EventFilter } from '../../generated/site-orval/models.ts'
import { getSiteEventsActionsSuspenseQueryOptions } from '../../generated/site-orval/site-events/site-events.ts'
import { useAnalyticsChannelNames } from '../../hooks/useAnalyticsChannelNames.ts'
import {
  codeGroups,
  useEventActionFilter,
  useEventActionGroups,
  useEventActionLabel,
} from '../../hooks/useEventActionLabel.ts'
import {
  isCustomerEventAction,
  isInstanceActivity,
  isSystemEvent,
  systemEventChannels,
} from '../../utils/systemEvents.ts'
import type { RuleValues } from './ruleValues.ts'

type Triggers = (Omit<RuleValues['triggerEvents'][number], 'filter'> & {
  filter?: EventFilter | ConditionDraft
})[]
const systemActions = Object.values(RuleTriggerAction)

function selectionFor(action: string): Triggers[number]['selection'] {
  const system = systemActions.find((known) => known === action)
  if (system !== undefined) {
    return { kind: 'system', action: system }
  }
  if (isInstanceActivity(action)) {
    return { kind: 'instanceActivity', action }
  }
  return { kind: 'customer', action }
}

export function RuleTriggerField({ workspaceId }: { workspaceId: string }) {
  const { t } = useTranslation()
  return (
    <QueryBoundary fallback={<BlockSkeleton />} errorTitle={t(($) => $.alerts.ruleLoadErrorTitle)}>
      <LoadedRuleTriggerField workspaceId={workspaceId} />
    </QueryBoundary>
  )
}

function LoadedRuleTriggerField({ workspaceId }: { workspaceId: string }) {
  const { t } = useTranslation()
  const { field, error } = useBoundField<Triggers>()
  const refusals = useRefusals()
  const actionFilter = useEventActionFilter()
  const eventGroups = useEventActionGroups()
  const labelOf = useEventActionLabel()
  const channelNames = useAnalyticsChannelNames()
  const tracked = useSuspenseQuery(getSiteEventsActionsSuspenseQueryOptions(workspaceId))
  const observed = tracked.data.actions.filter(
    (action) => isCustomerEventAction(action) || isInstanceActivity(action),
  )
  const choices = codeGroups(eventGroups([...systemActions, ...observed]))
  const triggers = field.state.value

  return (
    <>
      <TagsInput
        name={field.name}
        label={t(($) => $.rules.triggerEventsLabel)}
        description={t(($) => $.rules.triggerEventsHint)}
        placeholder={t(($) => $.rules.triggerEventsPlaceholder)}
        withAsterisk
        value={triggers.map(({ selection }) => selection.action)}
        data={choices}
        renderOption={({ option }) => <EventActionOption action={option.value} />}
        filter={actionFilter}
        error={
          error ??
          refusals.find(({ path }) => /^\[\d+\]\.selection\.(action|kind)$/.test(path))?.message
        }
        onChange={(actions) =>
          field.handleChange(
            actions.map(
              (action) =>
                triggers.find((row) => row.selection.action === action) ?? {
                  selection: selectionFor(action),
                },
            ),
          )
        }
      />
      {triggers.length > 0 && (
        <Accordion>
          {triggers.map(({ selection, filter }, i) => {
            const { action } = selection
            const applicable = isSystemEvent(action) ? systemEventChannels(action) : []
            const allowed = isSystemEvent(action) ? systemEventChannels(action, 'rule') : []
            const channels = selection.kind === 'system' ? selection.channels : undefined
            const at = `[${i}]`
            const update = (next: Triggers[number]) =>
              field.handleChange(triggers.map((row, index) => (index === i ? next : row)))

            return (
              <Accordion.Item key={action} value={action}>
                <Accordion.Control>{labelOf(action)}</Accordion.Control>
                <Accordion.Panel>
                  <Stack>
                    {selection.kind === 'system' && applicable.length > 1 && (
                      <MultiSelect
                        label={t(($) => $.automations.triggerChannels)}
                        required={allowed.length < applicable.length}
                        data={allowed.map((channel) => ({
                          value: channel,
                          label: channelNames[channel],
                        }))}
                        value={channels ?? []}
                        error={refusalsUnder(refusals, `${at}.selection.channels`)[0]?.message}
                        onChange={(picked) =>
                          update({
                            selection: {
                              ...selection,
                              channels: allowed.filter((channel) => picked.includes(channel)),
                            },
                            ...(filter === undefined ? {} : { filter }),
                          })
                        }
                      />
                    )}
                    <EventFilterBuilder
                      workspaceId={workspaceId}
                      label={t(($) => $.automations.triggerFilterLabel)}
                      action={action}
                      {...(channels?.length ? { channels } : {})}
                      value={filter ?? emptyGroup}
                      onChange={(next) =>
                        update(testsNothing(next) ? { selection } : { selection, filter: next })
                      }
                      errors={refusalsUnder(refusals, `${at}.filter`)}
                    />
                  </Stack>
                </Accordion.Panel>
              </Accordion.Item>
            )
          })}
        </Accordion>
      )}
    </>
  )
}
