import { Badge, Group, Text } from '@mantine/core'
import { useTranslation } from 'react-i18next'

// The Segment a use names (ADR 0316): its current name, read live, and the mark of an archived one.
export function SegmentName({ segment }: { segment: { name: string; archivedAt: string | null } }) {
  const { t } = useTranslation()
  return (
    <Group gap="xs" wrap="nowrap">
      <Text size="sm">{segment.name}</Text>
      {segment.archivedAt && (
        <Badge color="gray" variant="light" size="sm">
          {t(($) => $.archive.archived)}
        </Badge>
      )}
    </Group>
  )
}
