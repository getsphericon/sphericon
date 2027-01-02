import { Alert, EmptyState, Group, Text } from '@mantine/core'
import { useQuery, useSuspenseQuery } from '@tanstack/react-query'
import { countBy } from 'es-toolkit'
import { useTranslation } from 'react-i18next'

import { DataTable } from '../../components/DataTable.tsx'
import { RowLink } from '../../components/RowLink.tsx'
import { isBehind } from '../../components/segments/pinnedVersion.ts'
import {
  getSiteSegmentUsesListSuspenseQueryOptions,
  getSiteSegmentUsesListQueryOptions,
} from '../../generated/site-orval/site-segments/site-segments.ts'
import { segmentUseLink } from './segmentUseLink.ts'

// What pins a Segment's versions (ADR 0316): each armed Broadcast and On-site form,
// with the version it pinned. Nothing is shown for a Segment nothing uses.
export function SegmentUses({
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
  const options = getSiteSegmentUsesListSuspenseQueryOptions(workspaceId, segmentId)
  const { data } = useSuspenseQuery(options)
  return (
    <DataTable
      data={data.items}
      getRowId={(use) => `${use.kind}-${use.id}`}
      rowClick={{ link: (use) => segmentUseLink(workspaceId, segmentId, use) }}
      search={false}
      switches={<Text variant="strong">{t(($) => $.segments.uses.title)}</Text>}
      emptyState={<EmptyState title={t(($) => $.segments.uses.empty)} />}
      refreshQueryKey={options.queryKey}
      columns={[
        {
          accessorKey: 'name',
          header: t(($) => $.segments.uses.name),
          cell: ({ row: { original: use } }) => (
            <RowLink link={segmentUseLink(workspaceId, segmentId, use)}>{use.name}</RowLink>
          ),
        },
        {
          accessorKey: 'kind',
          header: t(($) => $.segments.uses.kind),
          cell: ({ row: { original: use } }) => t(($) => $.usedByKind[use.kind]),
        },
        {
          accessorKey: 'segmentVersion',
          header: t(($) => $.segments.uses.version),
          cell: ({ row: { original: use } }) => (
            <Group gap="xs" wrap="nowrap">
              <Text size="sm">{use.segmentVersion}</Text>
              {isBehind(use.segmentVersion, latest) && (
                <Text size="xs" c="dimmed">
                  {t(($) => $.segments.uses.behind, { latest })}
                </Text>
              )}
            </Group>
          ),
        },
      ]}
    />
  )
}

// A notice before a Condition change is saved (ADR 0316): saving makes the next version, and the
// uses on the current one stay on it. Nothing is shown when no use is on the current version.
export function SegmentSaveNotice({
  workspaceId,
  segmentId,
  version,
}: {
  workspaceId: string
  segmentId: string
  // The number of the Segment's version now.
  version: number
}) {
  const { t } = useTranslation()
  // A failed read only hides the notice: the save is not blocked by it.
  const { data } = useQuery(getSiteSegmentUsesListQueryOptions(workspaceId, segmentId))
  const pinned = (data?.items ?? []).filter((use) => use.segmentVersion === version)
  if (pinned.length === 0) {
    return null
  }
  const counts = countBy(pinned, (use) => use.kind)
  // Each kind that has uses on the version, as a count with its name; a kind with none is left out.
  const uses: string[] = []
  if (counts.broadcast) {
    uses.push(t(($) => $.segments.uses.noticeBroadcasts, { count: counts.broadcast }))
  }
  if (counts.broadcastSeries) {
    uses.push(t(($) => $.segments.uses.noticeSeries, { count: counts.broadcastSeries }))
  }
  if (counts.onsiteForm) {
    uses.push(t(($) => $.segments.uses.noticeForms, { count: counts.onsiteForm }))
  }
  return (
    <Alert color="yellow" title={t(($) => $.segments.uses.noticeTitle, { next: version + 1 })}>
      {t(($) => $.segments.uses.notice, {
        count: pinned.length,
        version,
        uses,
      })}
    </Alert>
  )
}
