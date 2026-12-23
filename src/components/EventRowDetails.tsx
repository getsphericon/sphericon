import { JsonViewer } from '@mantine/code-highlight'
import { DataList, SimpleGrid, Stack, Text } from '@mantine/core'
import { useTranslation } from 'react-i18next'

import type { SiteEventResource } from '../generated/site-orval/models.ts'
import { useFormat } from '../hooks/useFormat.ts'

// Expanded-row body for tracking-event tables. `detailed` adds the heading and the
// created-at row used by the workspace activity feed. DataTable calls its expansion renderer as a
// function, so a table's renderer mounts it as a component, which then owns its hooks.
export function EventRowDetails({
  record,
  detailed = false,
}: {
  record: SiteEventResource
  detailed?: boolean
}) {
  const { formatDateTime } = useFormat()
  const { t } = useTranslation()
  const channel = record.system?.channel ?? record.channel
  return (
    <Stack p="md" gap="xs">
      {detailed ? <Text variant="strong">{t(($) => $.activity.details)}</Text> : null}
      <SimpleGrid cols={{ base: 1, sm: 2 }}>
        <DataList>
          {channel ? (
            <DataList.Item>
              <DataList.ItemLabel>{t(($) => $.activity.channel)}</DataList.ItemLabel>
              <DataList.ItemValue>{t(($) => $.broadcasts.channels[channel])}</DataList.ItemValue>
            </DataList.Item>
          ) : null}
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
          <Text size="sm" variant="strong">
            {t(($) => $.activity.properties)}
          </Text>
          {record.system?.redacted ? (
            <Text size="sm" c="dimmed">
              {t(($) => $.activity.erasedProperties)}
            </Text>
          ) : null}
          <JsonViewer
            value={record.system ? record.system.properties : record.properties}
            withChevrons
          />
        </Stack>
      </SimpleGrid>
    </Stack>
  )
}
