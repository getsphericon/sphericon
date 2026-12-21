import { Alert, EmptyState, Group, Text } from '@mantine/core'
import { useQuery, useSuspenseQuery } from '@tanstack/react-query'
import { linkOptions } from '@tanstack/react-router'
import { useTranslation } from 'react-i18next'

import { DataTable } from '../../components/DataTable.tsx'
import { RowLink } from '../../components/RowLink.tsx'
import { isBehind } from '../../components/segments/pinnedVersion.ts'
import type { SegmentUse } from '../../generated/site-orval/models.ts'
import {
  getSiteSegmentUsesListSuspenseQueryOptions,
  getSiteSegmentUsesListQueryOptions,
} from '../../generated/site-orval/site-segments/site-segments.ts'
import { useFormat } from '../../hooks/useFormat.ts'
import { Route as automationReportRoute } from '../../routes/workspaces/$workspaceId/automations/$automationId/report.tsx'
import { Route as onsiteFormRoute } from '../../routes/workspaces/$workspaceId/onsite-forms/$onsiteFormId/index.tsx'
import { broadcastRoutes } from '../../utils/broadcastRoutes.ts'

// Where the use is read: a Broadcast's report, an Automation's report, an On-site form's page.
function linkFor(workspaceId: string, use: SegmentUse) {
  if (use.kind === 'broadcast') {
    return linkOptions({
      to: broadcastRoutes[use.channel ?? 'email'].report,
      params: { workspaceId, broadcastId: use.id },
    })
  }
  if (use.kind === 'automation') {
    return linkOptions({
      to: automationReportRoute.to,
      params: { workspaceId, automationId: use.id },
    })
  }
  return linkOptions({
    to: onsiteFormRoute.to,
    params: { workspaceId, onsiteFormId: use.id },
  })
}

// What pins a Segment's versions (ADR 0316): each armed Broadcast, Automation and On-site form,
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
      rowClick={{ link: (use) => linkFor(workspaceId, use) }}
      search={false}
      switches={<Text fw={600}>{t(($) => $.segments.uses.title)}</Text>}
      emptyState={<EmptyState title={t(($) => $.segments.uses.empty)} />}
      refreshQueryKey={options.queryKey}
      columns={[
        {
          accessorKey: 'name',
          header: t(($) => $.segments.uses.name),
          cell: ({ row: { original: use } }) => (
            <RowLink link={linkFor(workspaceId, use)}>{use.name}</RowLink>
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
  const { locale } = useFormat()
  // A failed read only hides the notice: the save is not blocked by it.
  const { data } = useQuery(getSiteSegmentUsesListQueryOptions(workspaceId, segmentId))
  const pinned = (data?.items ?? []).filter((use) => use.segmentVersion === version)
  if (pinned.length === 0) {
    return null
  }
  const count = (kind: SegmentUse['kind']) => pinned.filter((use) => use.kind === kind).length
  // Each kind that has uses on the version, as a count with its name; a kind with none is left out.
  const uses: string[] = []
  if (count('broadcast') > 0) {
    uses.push(t(($) => $.segments.uses.noticeBroadcasts, { count: count('broadcast') }))
  }
  if (count('automation') > 0) {
    uses.push(t(($) => $.segments.uses.noticeAutomations, { count: count('automation') }))
  }
  if (count('onsiteForm') > 0) {
    uses.push(t(($) => $.segments.uses.noticeForms, { count: count('onsiteForm') }))
  }
  return (
    <Alert color="yellow" title={t(($) => $.segments.uses.noticeTitle, { next: version + 1 })}>
      {t(($) => $.segments.uses.notice, {
        count: pinned.length,
        version,
        uses: new Intl.ListFormat(locale).format(uses),
      })}
    </Alert>
  )
}
