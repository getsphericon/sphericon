import { JsonViewer } from '@mantine/code-highlight'
import { DataList, Stack, Text } from '@mantine/core'
import { useTranslation } from 'react-i18next'

import type { SiteEventResource } from '../generated/site/types.gen.ts'
import { useFormat } from '../hooks/useFormat.ts'

// Expanded-row body for tracking-event tables. `detailed` adds the heading and the
// created-at row used by the workspace activity feed.
export function EventRowDetails({
  record,
  detailed = false,
}: {
  record: SiteEventResource
  detailed?: boolean
}) {
  const { formatDateTime } = useFormat()
  const { t } = useTranslation()
  return (
    <Stack p="md" gap="xs">
      {detailed ? <Text fw={700}>{t(($) => $.activity.details)}</Text> : null}
      <DataList>
        <DataList.Item>
          <DataList.ItemLabel>{t(($) => $.activity.subjectId)}</DataList.ItemLabel>
          <DataList.ItemValue>{record.subjectId}</DataList.ItemValue>
        </DataList.Item>
        <DataList.Item>
          <DataList.ItemLabel>{t(($) => $.activity.occurredAt)}</DataList.ItemLabel>
          <DataList.ItemValue>{formatDateTime(record.occurredAt)}</DataList.ItemValue>
        </DataList.Item>
        {detailed ? (
          <DataList.Item>
            <DataList.ItemLabel>{t(($) => $.activity.createdAt)}</DataList.ItemLabel>
            <DataList.ItemValue>{formatDateTime(record.createdAt)}</DataList.ItemValue>
          </DataList.Item>
        ) : null}
        <DataList.Item>
          <DataList.ItemLabel>{t(($) => $.activity.properties)}</DataList.ItemLabel>
          <DataList.ItemValue>
            <JsonViewer value={record.properties} withChevrons />
          </DataList.ItemValue>
        </DataList.Item>
      </DataList>
    </Stack>
  )
}

export function DetailedEventRowDetails({ record }: { record: SiteEventResource }) {
  return <EventRowDetails record={record} detailed />
}
