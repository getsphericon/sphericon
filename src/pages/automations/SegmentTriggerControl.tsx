import { Button, Select, Stack, Text } from '@mantine/core'
import { useDebouncedValue } from '@mantine/hooks'
import { useQuery, useSuspenseQuery } from '@tanstack/react-query'
import { useContext, useDeferredValue, useState } from 'react'
import { useTranslation } from 'react-i18next'

import { ConditionPreview } from '../../components/conditions/ConditionPreview.tsx'
import { QueryBoundary } from '../../components/QueryBoundary.tsx'
import { BlockSkeleton } from '../../components/Skeletons.tsx'
import {
  siteSegmentsGetOptions,
  siteSegmentsListOptions,
} from '../../generated/site/@tanstack/react-query.gen.ts'
import type { SegmentTrigger, SiteSegmentResource } from '../../generated/site/types.gen.ts'
import { zSiteSegmentsListQuery } from '../../generated/site/zod.gen.ts'
import { Route as workspaceRoute } from '../../routes/workspaces/$workspaceId/route.tsx'
import { maxPageSize } from '../../utils/bounds.ts'
import type { TriggerDraft } from './definition.ts'
import { PanelNode } from './stepValidator.ts'
import { useControlError } from './useFilterErrors.ts'

interface SegmentTriggerControlProps {
  segment: TriggerDraft['segment']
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
  const source = useQuery({
    ...siteSegmentsGetOptions({ path: { workspaceId, id: segment?.id ?? '' } }),
    enabled: segment !== undefined,
  })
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
      {segment?.reviewed && (
        <ReviewedSegment
          reviewed={segment.reviewed}
          current={source.data}
          sourceError={source.isError}
          refreshing={segment.refresh === true}
          workspaceId={workspaceId}
          onRefresh={() => onChange({ ...segment, refresh: true })}
        />
      )}
      {segment && !segment.reviewed && (
        <Text size="sm">{t(($) => $.automations.segment.saveToReview)}</Text>
      )}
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
    const label = selected.reviewed?.segmentName ?? source?.name
    if (label) {
      options.push({ value: selected.id, label, disabled: Boolean(source?.archivedAt) })
    }
  }
  return options
}

function ReviewedSegment({
  reviewed,
  current,
  sourceError,
  refreshing,
  workspaceId,
  onRefresh,
}: {
  reviewed: SegmentTrigger
  current: SiteSegmentResource | undefined
  sourceError: boolean
  refreshing: boolean
  workspaceId: string
  onRefresh: () => void
}) {
  const { t } = useTranslation()
  const canRefresh = current?.archivedAt === null && current.revision !== reviewed.segmentRevision
  return (
    <>
      <Text size="sm">
        {t(($) => $.automations.segment.reviewed, {
          name: reviewed.segmentName,
          revision: reviewed.segmentRevision,
        })}
      </Text>
      {current?.archivedAt && <Text size="sm">{t(($) => $.automations.segment.archived)}</Text>}
      {sourceError && <Text size="sm">{t(($) => $.automations.segment.unavailable)}</Text>}
      {canRefresh && !refreshing && (
        <>
          <Text size="sm">{t(($) => $.automations.segment.changed)}</Text>
          <Button variant="light" onClick={onRefresh}>
            {t(($) => $.automations.segment.refresh)}
          </Button>
        </>
      )}
      {refreshing && <Text size="sm">{t(($) => $.automations.segment.refreshPending)}</Text>}
      <ConditionPreview
        key={`${reviewed.segmentId}:${reviewed.segmentRevision}`}
        workspaceId={workspaceId}
        condition={reviewed.condition}
      />
    </>
  )
}
