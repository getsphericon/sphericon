import { Select, Stack, Text } from '@mantine/core'
import { useDebouncedValue } from '@mantine/hooks'
import { skipToken, useQuery, useSuspenseQuery } from '@tanstack/react-query'
import { useContext, useDeferredValue, useState } from 'react'
import { useTranslation } from 'react-i18next'

import { ConditionPreview } from '../../components/conditions/ConditionPreview.tsx'
import { QueryBoundary } from '../../components/QueryBoundary.tsx'
import { isBehind } from '../../components/segments/pinnedVersion.ts'
import { BlockSkeleton } from '../../components/Skeletons.tsx'
import {
  siteSegmentsGetOptions,
  siteSegmentsListOptions,
  siteSegmentVersionsGetOptions,
} from '../../generated/site/@tanstack/react-query.gen.ts'
import type { SiteSegmentResource } from '../../generated/site/types.gen.ts'
import { zSiteSegmentsListQuery } from '../../generated/site/zod.gen.ts'
import { Route as workspaceRoute } from '../../routes/workspaces/$workspaceId/route.tsx'
import { maxPageSize } from '../../utils/bounds.ts'
import type { TriggerDraft } from './definition.ts'
import { PanelNode } from './stepValidator.ts'
import { useControlError } from './useFilterErrors.ts'

interface SegmentTriggerControlProps {
  segment: TriggerDraft['segment']
  // The live version's Trigger, shown beside a draft (TriggerDraft's liveSegment).
  live: TriggerDraft['liveSegment']
  onChange: (segment: TriggerDraft['segment']) => void
}

export function SegmentTriggerControl(props: SegmentTriggerControlProps) {
  const { t } = useTranslation()
  const [search, setSearch] = useState('')
  const [query] = useDebouncedValue(search.trim(), 250)
  const deferredQuery = useDeferredValue(query)
  return (
    <QueryBoundary
      fallback={<BlockSkeleton />}
      errorTitle={t(($) => $.alerts.segmentLoadErrorTitle)}
      resetKeys={[deferredQuery]}
    >
      <LoadedSegmentTriggerControl {...props} query={deferredQuery} onSearchChange={setSearch} />
    </QueryBoundary>
  )
}

function LoadedSegmentTriggerControl({
  segment,
  live,
  onChange,
  query,
  onSearchChange,
}: SegmentTriggerControlProps & { query: string; onSearchChange: (search: string) => void }) {
  const { t } = useTranslation()
  const { workspaceId } = workspaceRoute.useParams()
  const errorOf = useControlError()
  const panel = useContext(PanelNode)
  const segments = useSuspenseQuery(
    siteSegmentsListOptions({
      path: { workspaceId },
      query: { pageSize: maxPageSize(zSiteSegmentsListQuery), ...(query && { search: query }) },
    }),
  )
  const sourceOptions = siteSegmentsGetOptions({
    path: { workspaceId, segmentId: segment?.id ?? '' },
  })
  // Nothing is chosen yet: the placeholder id only keys the query, which skipToken never runs.
  const source = useQuery({ ...sourceOptions, ...(!segment && { queryFn: skipToken }) })
  const options = segmentOptions(segments.data.items, segment, source.data)

  return (
    <Stack gap="xs">
      <Select
        label={t(($) => $.automations.segment.label)}
        searchable
        onSearchChange={onSearchChange}
        value={segment?.id ?? null}
        data={options}
        error={errorOf('segmentId')}
        onChange={(id) => onChange(id === null ? undefined : { id })}
      />
      {segment && (
        <PinnedSegment
          segment={segment}
          current={source.data}
          sourceError={source.isError}
          workspaceId={workspaceId}
        />
      )}
      {live && <LiveSegmentPin live={live} />}
      {Object.entries(panel.refusals)
        .filter(([path]) => path === 'condition' || path.startsWith('condition.'))
        .flatMap(([path, errors]) =>
          errors.map((error) => (
            <Text key={`${path}:${error}`} size="sm" c="red">
              {error}
            </Text>
          )),
        )}
    </Stack>
  )
}

function segmentOptions(
  segments: SiteSegmentResource[],
  selected: TriggerDraft['segment'],
  source: SiteSegmentResource | undefined,
) {
  const options: { value: string; label: string; disabled?: boolean }[] = segments.map(
    ({ id, name }) => ({ value: id, label: name }),
  )
  if (selected && !options.some(({ value }) => value === selected.id)) {
    const label = selected.trigger?.segment.name ?? source?.name
    if (label) {
      options.push({ value: selected.id, label, disabled: Boolean(source?.archivedAt) })
    }
  }
  return options
}

/**
 * The version of the Segment the trigger observes: the one a live version pinned, with a mark when
 * the Segment has a newer one; a draft follows the latest version, which Publish pins.
 */
function PinnedSegment({
  segment,
  current,
  sourceError,
  workspaceId,
}: {
  segment: NonNullable<TriggerDraft['segment']>
  current: SiteSegmentResource | undefined
  sourceError: boolean
  workspaceId: string
}) {
  const { t } = useTranslation()
  const pinned = segment.trigger?.segmentVersion ?? null
  const versionOptions = siteSegmentVersionsGetOptions({
    path: { workspaceId, segmentId: segment.id, number: pinned ?? 0 },
  })
  // A draft pins no version: the placeholder number only keys the query, which skipToken never runs.
  const version = useQuery({
    ...versionOptions,
    ...(pinned === null && { queryFn: skipToken }),
  })
  const condition = pinned === null ? current?.condition : version.data?.condition
  const latest = current?.version
  return (
    <>
      <Text size="sm">
        {pinned === null
          ? t(($) => $.automations.segment.follows)
          : t(($) => $.automations.segment.pinned, { version: pinned })}
      </Text>
      {current?.archivedAt && <Text size="sm">{t(($) => $.automations.segment.archived)}</Text>}
      {sourceError && <Text size="sm">{t(($) => $.automations.segment.unavailable)}</Text>}
      {isBehind(pinned, latest) && (
        <Text size="sm">{t(($) => $.automations.segment.newer, { version: latest })}</Text>
      )}
      {condition && (
        <ConditionPreview
          key={`${segment.id}:${pinned ?? 'latest'}:${current?.version ?? ''}`}
          workspaceId={workspaceId}
          condition={condition}
        />
      )}
    </>
  )
}

// The version of the Segment the live version observes, beside a draft that follows the latest one,
// with a mark when the Segment has a newer version than the live one pinned.
function LiveSegmentPin({ live }: { live: NonNullable<TriggerDraft['liveSegment']> }) {
  const { t } = useTranslation()
  if (live.segmentVersion === null) {
    return null
  }
  return (
    <>
      <Text size="sm">
        {t(($) => $.automations.segment.livePinned, {
          name: live.segment.name,
          version: live.segmentVersion,
        })}
      </Text>
      {isBehind(live.segmentVersion, live.segment.version) && (
        <Text size="sm">
          {t(($) => $.automations.segment.newer, { version: live.segment.version })}
        </Text>
      )}
    </>
  )
}
