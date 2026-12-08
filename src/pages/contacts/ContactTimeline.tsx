import { Group, Select, Stack, Table, Text, Title } from '@mantine/core'
import { useSuspenseQuery } from '@tanstack/react-query'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'

import { EventActionName } from '../../components/EventActionName.tsx'
import { QueryBoundary } from '../../components/QueryBoundary.tsx'
import { BlockSkeleton } from '../../components/Skeletons.tsx'
import { TableRefresh } from '../../components/TableRefresh.tsx'
import { siteEventsContactTimelineOptions } from '../../generated/site/@tanstack/react-query.gen.ts'
import { useEventActionLabel } from '../../hooks/useEventActionLabel.ts'
import { useFormat } from '../../hooks/useFormat.ts'

interface Props {
  workspaceId: string
  contactId: string
  includeMachine: boolean
}

export function ContactTimeline(props: Props) {
  const { t } = useTranslation()
  return (
    <QueryBoundary fallback={<BlockSkeleton />} errorTitle={t(($) => $.activity.loadErrorTitle)}>
      <TimelineGrid {...props} />
    </QueryBoundary>
  )
}

function TimelineGrid({ workspaceId, contactId, includeMachine }: Props) {
  const { t } = useTranslation()
  const { formatDay, formatNumber } = useFormat()
  const options = siteEventsContactTimelineOptions({
    path: { workspaceId },
    query: { contactId, includeMachine },
  })
  const { days, points } = useSuspenseQuery(options).data
  const lanes = Map.groupBy(points, (point) => point.action)
  const [actionFilter, setActionFilter] = useState<string | null>(null)
  const labelOf = useEventActionLabel()
  const first = days.at(0)
  const last = days.at(-1)
  const title = t(($) => $.activity.timelineTitle)
  return (
    <Stack>
      <Group justify="space-between">
        <Title order={6}>{title}</Title>
        <Select
          size="xs"
          clearable
          searchable
          aria-label={t(($) => $.activity.action)}
          placeholder={t(($) => $.activity.action)}
          value={actionFilter}
          onChange={setActionFilter}
          data={Array.from(lanes.keys(), (value) => ({ value, label: labelOf(value) }))}
        />
        <TableRefresh queryKey={options.queryKey} />
      </Group>
      {points.length === 0 || (actionFilter && !lanes.has(actionFilter)) ? (
        <Text size="sm" c="dimmed">
          {actionFilter ? t(($) => $.table.noSearchResults) : t(($) => $.activity.timelineEmpty)}
        </Text>
      ) : (
        <Table.ScrollContainer minWidth={880}>
          <Table aria-label={title} horizontalSpacing={3} verticalSpacing={4} fz="xs">
            <Table.Thead>
              <Table.Tr>
                <Table.Th>{t(($) => $.activity.action)}</Table.Th>
                {days.map((day) => (
                  <Table.Th
                    key={day}
                    ta="center"
                    scope="col"
                    title={formatDay(day)}
                    aria-label={formatDay(day)}
                  >
                    {day.slice(-2)}
                  </Table.Th>
                ))}
              </Table.Tr>
            </Table.Thead>
            <Table.Tbody>
              {Array.from(lanes, ([action, entries]) => {
                if (actionFilter && action !== actionFilter) {
                  return null
                }
                const counts = new Map(entries.map(({ day, count }) => [day, count]))
                return (
                  <Table.Tr key={action}>
                    <Table.Th scope="row">
                      <EventActionName action={action} />
                    </Table.Th>
                    {days.map((day) => {
                      const count = counts.get(day)
                      return (
                        <Table.Td
                          key={day}
                          ta="center"
                          bg={count ? 'var(--mantine-primary-color-light)' : 'transparent'}
                          title={formatDay(day)}
                        >
                          {count ? formatNumber(count) : '·'}
                        </Table.Td>
                      )
                    })}
                  </Table.Tr>
                )
              })}
            </Table.Tbody>
            {first && last ? (
              <Table.Caption>{`${formatDay(first)} – ${formatDay(last)}`}</Table.Caption>
            ) : null}
          </Table>
        </Table.ScrollContainer>
      )}
    </Stack>
  )
}
