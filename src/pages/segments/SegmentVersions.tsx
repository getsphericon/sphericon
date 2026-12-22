import { Badge, Group, Text } from '@mantine/core'
import { useNavigate } from '@tanstack/react-router'
import { useTranslation } from 'react-i18next'

import { PagedTable } from '../../components/PagedTable.tsx'
import { RelativeTime } from '../../components/RelativeTime.tsx'
import { AuthorLine } from '../../components/ReviewBlock.tsx'
import { conditionText } from '../../components/segments/conditionText.ts'
import { getSiteSegmentVersionsListQueryOptions } from '../../generated/site-orval/site-segments/site-segments.ts'
import { useEventActionLabel } from '../../hooks/useEventActionLabel.ts'
import { useFormat } from '../../hooks/useFormat.ts'
import { Route as segmentsDetailRoute } from '../../routes/workspaces/$workspaceId/segments/$segmentId/index.tsx'
import { segmentVersionsListParams } from '../../utils/listParams.ts'

// A Segment's versions, newest first, a page at a time (ADR 0316): each state its Condition has
// had, with its number, when it was made, by whom and the Condition in words. The latest, which
// the Segment's own Condition is, is marked.
export function SegmentVersions({
  workspaceId,
  segmentId,
  latest,
}: {
  workspaceId: string
  segmentId: string
  // The number of the Segment's latest version.
  latest: number
}) {
  const { t } = useTranslation()
  const labelOf = useEventActionLabel()
  const { formatDay, formatNumber, formatMoney } = useFormat()
  const navigate = useNavigate()
  const { versionsPage } = segmentsDetailRoute.useSearch()

  return (
    <PagedTable
      onPageChange={(next) =>
        void navigate({ to: '.', search: (prev) => ({ ...prev, versionsPage: next }) })
      }
      options={getSiteSegmentVersionsListQueryOptions(
        workspaceId,
        segmentId,
        segmentVersionsListParams(versionsPage),
      )}
      loadErrorTitle={t(($) => $.alerts.loadErrorTitle)}
      collection={t(($) => $.segments.versions.title)}
      empty={{ title: t(($) => $.segments.versions.empty) }}
      rowClick="none"
      columns={[
        {
          accessorKey: 'number',
          header: t(($) => $.segments.versions.number),
          size: 140,
          cell: ({ row: { original: version } }) => (
            <Group gap="xs" wrap="nowrap">
              <Text size="sm">{version.number}</Text>
              {version.number === latest && (
                <Badge variant="light">{t(($) => $.segments.versions.latest)}</Badge>
              )}
            </Group>
          ),
        },
        {
          accessorKey: 'createdAt',
          header: t(($) => $.segments.versions.madeAt),
          cell: ({ row: { original: version } }) => <RelativeTime value={version.createdAt} />,
        },
        {
          accessorKey: 'author',
          header: t(($) => $.segments.versions.author),
          cell: ({ row: { original: version } }) =>
            version.author ? (
              <AuthorLine author={version.author} />
            ) : (
              <Text size="sm" c="dimmed">
                {t(($) => $.segments.versions.noAuthor)}
              </Text>
            ),
        },
        {
          accessorKey: 'condition',
          header: t(($) => $.segments.conditionLabel),
          cell: ({ row: { original: version } }) => (
            <Text size="sm">
              {conditionText(
                { t, labelOf, formatDay, formatNumber, formatMoney },
                version.condition,
              )}
            </Text>
          ),
        },
      ]}
    />
  )
}
