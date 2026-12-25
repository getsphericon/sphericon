import { Card, Group, Loader, Stack, Text } from '@mantine/core'
import { useDebouncedValue } from '@mantine/hooks'
import { useQuery, useSuspenseQuery } from '@tanstack/react-query'
import { isEqual } from 'es-toolkit'
import { useDeferredValue } from 'react'
import { useTranslation } from 'react-i18next'

import { toCondition } from '../../components/conditions/condition.ts'
import type { ConditionDraft } from '../../components/conditions/condition.ts'
import { QueryBoundary } from '../../components/QueryBoundary.tsx'
import { BlockSkeleton } from '../../components/Skeletons.tsx'
import { useBoundField } from '../../forms/useBoundField.ts'
import type { SegmentCondition, SegmentConditionInput } from '../../generated/site-orval/models.ts'
import {
  getSiteSegmentsPreviewQueryOptions,
  getSiteSegmentsPreviewSuspenseQueryOptions,
} from '../../generated/site-orval/site-segments/site-segments.ts'
import { ContactSample } from './ContactSample.tsx'

// How long the Condition rests before it is counted, so that typing a value is one count.
const SETTLE_MS = 400

// The width of a contact's row, beside the Condition; under it, the match is as wide as the form.
const MATCH_WIDTH = 270

// SegmentMatch is whom the Condition being edited matches: how many active Contacts and the first
// of them, counted again once an edit settles. The last answer stays, with a loader beside it,
// until the next is in. A draft the builder has not finished (a blank count, day or key) is not
// counted. `saved` is the stored Condition of an edit.
export function SegmentMatch({
  workspaceId,
  saved,
}: {
  workspaceId: string
  saved: SegmentCondition | undefined
}) {
  const { t } = useTranslation()
  const { field } = useBoundField<ConditionDraft>()
  const draft = field.state.value
  const [settled] = useDebouncedValue(draft, SETTLE_MS)
  const shown = useDeferredValue(settled)
  const condition = toCondition(shown, 'segment')

  return (
    <Card
      component="section"
      withBorder
      w={{ base: '100%', lg: MATCH_WIDTH }}
      flex="none"
      aria-label={t(($) => $.segments.matchingContacts)}
    >
      {condition === undefined ? (
        <Text size="sm" c="dimmed">
          {t(($) => $.segments.previewUnfinished)}
        </Text>
      ) : (
        <QueryBoundary
          fallback={<BlockSkeleton />}
          errorTitle={t(($) => $.alerts.segmentPreviewErrorTitle)}
          resetKeys={[shown]}
        >
          <Match
            workspaceId={workspaceId}
            condition={condition}
            saved={saved}
            counting={shown !== draft}
          />
        </QueryBoundary>
      )}
    </Card>
  )
}

function Match({
  workspaceId,
  condition,
  saved,
  counting,
}: {
  workspaceId: string
  condition: SegmentConditionInput
  saved: SegmentCondition | undefined
  counting: boolean
}) {
  const { t } = useTranslation()
  const { data } = useSuspenseQuery(
    getSiteSegmentsPreviewSuspenseQueryOptions(workspaceId, { condition }),
  )
  return (
    <Stack>
      <Stack gap={4}>
        <Group gap="xs">
          <Text size="xl" variant="strong">
            {t(($) => $.segments.previewCount, { count: data.count })}
          </Text>
          {counting && <Loader size="xs" />}
        </Group>
        {saved !== undefined && !isEqual(condition, saved) && (
          <SavedMatch workspaceId={workspaceId} condition={saved} />
        )}
        <UnknownEngagement count={data.unknownEngagement} />
      </Stack>
      <ContactSample workspaceId={workspaceId} contacts={data.contacts} />
    </Stack>
  )
}

// What the stored Condition matches, beside what the edited one does. A stored Condition that can
// no longer be counted (its Custom field is gone) only hides the comparison: the edit repairs it.
function SavedMatch({
  workspaceId,
  condition,
}: {
  workspaceId: string
  condition: SegmentCondition
}) {
  const { t } = useTranslation()
  const { data } = useQuery(getSiteSegmentsPreviewQueryOptions(workspaceId, { condition }))
  if (data === undefined) {
    return null
  }
  return (
    <Text size="sm" c="dimmed">
      {t(($) => $.segments.previewSaved, { matching: data.count })}
    </Text>
  )
}

// A count of opens or clicks is unknown for a Contact who is not tracked (ADR 0123): it is left
// out either way, and the author sees how many.
export function UnknownEngagement({ count }: { count: number }) {
  const { t } = useTranslation()
  if (count === 0) {
    return null
  }
  return (
    <Text size="sm" c="dimmed">
      {t(($) => $.segments.previewUnknownEngagement, { count })}
    </Text>
  )
}
