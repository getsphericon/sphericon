import { Group, Text } from '@mantine/core'
import { skipToken, useQuery } from '@tanstack/react-query'
import { Trans, useTranslation } from 'react-i18next'

import type { EntityId } from '../../generated/site-orval/models.ts'
import {
  getSiteSegmentsGetQueryOptions,
  getSiteSegmentVersionsGetQueryOptions,
} from '../../generated/site-orval/site-segments/site-segments.ts'
import { useEventActionLabel } from '../../hooks/useEventActionLabel.ts'
import { useFormat } from '../../hooks/useFormat.ts'
import { Route as segmentsDetailRoute } from '../../routes/workspaces/$workspaceId/segments/$segmentId/index.tsx'
import { AnchorLink } from '../RouterLink.tsx'
import { StatusIndicator } from '../StatusIndicator.tsx'
import { conditionText } from './conditionText.ts'
import { isBehind } from './pinnedVersion.ts'

// The audience (ADR 0316): the Segment by its current name, archived or not, and its Condition. Past
// draft the Broadcast pinned a version of the Segment, so an edit of the Segment since changes
// nothing for it: the Condition shown is the pinned version's, and a newer version is marked. A draft
// follows the Segment's latest. Its lines are siblings in whatever holds them: one under
// another in a report's Audience pair and in a confirmation.
export function SegmentAudience({
  workspaceId,
  segmentId: chosen,
  segmentVersion,
  labelled = false,
}: {
  workspaceId: string
  segmentId: EntityId | null
  segmentVersion: number | null
  // Its place already says it is the audience (a labelled pair), so only the Segment is named.
  labelled?: boolean
}) {
  const { t } = useTranslation()
  const labelOf = useEventActionLabel()
  const { formatDay, formatNumber, formatMoney } = useFormat()
  // A placeholder id or number only keys a query that skipToken never runs.
  const segmentOptions = getSiteSegmentsGetQueryOptions(workspaceId, chosen ?? '')
  const segmentQuery = useQuery({
    ...segmentOptions,
    ...(chosen === null && { queryFn: skipToken }),
  })
  const pinnedOptions = getSiteSegmentVersionsGetQueryOptions(
    workspaceId,
    chosen ?? '',
    segmentVersion ?? 0,
  )
  const unpinned = chosen === null || segmentVersion === null
  const pinnedQuery = useQuery({
    ...pinnedOptions,
    ...(unpinned && { queryFn: skipToken }),
  })

  if (chosen === null) {
    return null
  }
  const segment = segmentQuery.data
  if (!segment) {
    return null
  }
  const shown = segmentVersion === null ? segment.condition : pinnedQuery.data?.condition
  return (
    <>
      <Group gap="xs">
        <Text size="sm">
          {labelled ? (
            <AnchorLink to={segmentsDetailRoute.to} params={{ workspaceId, segmentId: segment.id }}>
              {segment.name}
            </AnchorLink>
          ) : (
            <Trans
              t={t}
              i18nKey={($) => $.broadcasts.audience.segment}
              values={{ name: segment.name }}
              components={{
                segmentLink: (
                  <AnchorLink
                    to={segmentsDetailRoute.to}
                    params={{ workspaceId, segmentId: segment.id }}
                  />
                ),
              }}
            />
          )}
        </Text>
        {segment.archivedAt && (
          <StatusIndicator type="stopped">{t(($) => $.archive.archived)}</StatusIndicator>
        )}
      </Group>
      {shown && (
        <Text size="sm" c="dimmed">
          {t(($) => $.broadcasts.audience.condition, {
            condition: conditionText({ t, labelOf, formatDay, formatNumber, formatMoney }, shown),
          })}
        </Text>
      )}
      {isBehind(segmentVersion, segment.version) && (
        <Text size="sm" c="dimmed">
          {t(($) => $.broadcasts.audience.changedSince, { version: segment.version })}
        </Text>
      )}
    </>
  )
}
