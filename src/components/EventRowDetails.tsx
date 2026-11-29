import { JsonViewer } from '@mantine/code-highlight'
import { DataList, SimpleGrid, Stack, Text } from '@mantine/core'
import { useTranslation } from 'react-i18next'

import type { SiteEventResource } from '../generated/site/types.gen.ts'
import { useFormat } from '../hooks/useFormat.ts'

// Expanded-row body for tracking-event tables. `detailed` adds the heading and the
// created-at row used by the workspace activity feed.
function EventRowDetails({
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
      <SimpleGrid cols={{ base: 1, sm: 2 }}>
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
        </DataList>
        <Stack gap="xs" miw={0}>
          <Text size="sm" fw={500}>
            {t(($) => $.activity.properties)}
          </Text>
          <JsonViewer value={record.properties} withChevrons />
        </Stack>
      </SimpleGrid>
    </Stack>
  )
}

// DataTable calls its expansion renderer directly. Mount the component so React owns its hooks.
export function ContactEventRowDetails({ record }: { record: SiteEventResource }) {
  return <EventRowDetails record={record} />
}

export function DetailedEventRowDetails({ record }: { record: SiteEventResource }) {
  return <EventRowDetails record={record} detailed />
}
