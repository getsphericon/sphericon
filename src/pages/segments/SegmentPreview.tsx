import { Button, Group, Text } from '@mantine/core'
import { useTranslation } from 'react-i18next'

import { toCondition } from '../../components/conditions/condition.ts'
import type { ConditionDraft } from '../../components/conditions/condition.ts'
import { siteSegmentsPreviewMutation } from '../../generated/site/@tanstack/react-query.gen.ts'
import type { SegmentConditionInput } from '../../generated/site/types.gen.ts'
import { useResourceMutation } from '../../hooks/useResourceMutation.ts'

// SegmentPreview counts the active Contacts the Segment's Condition being edited matches, on
// request; a draft the builder has not finished (a blank count, day or key) is not sent.
export function SegmentPreview({
  workspaceId,
  draft,
}: {
  workspaceId: string
  draft: ConditionDraft
}) {
  return <ConditionPreview workspaceId={workspaceId} condition={toCondition(draft, 'segment')} />
}

export function ConditionPreview({
  workspaceId,
  condition,
}: {
  workspaceId: string
  condition: SegmentConditionInput | undefined
}) {
  const { t } = useTranslation()
  // A preview changes nothing: it refreshes no query.
  const preview = useResourceMutation({
    mutation: siteSegmentsPreviewMutation(),
    invalidate: false,
    errorTitle: t(($) => $.alerts.segmentPreviewErrorTitle),
  })

  return (
    <Group>
      <Button
        variant="light"
        size="compact-sm"
        loading={preview.isPending}
        disabled={condition === undefined}
        onClick={() => {
          if (condition) {
            preview.mutate({ path: { workspaceId }, body: { condition } })
          }
        }}
      >
        {t(($) => $.segments.previewButton)}
      </Button>
      {preview.data ? (
        <Text size="sm">{t(($) => $.segments.previewCount, { count: preview.data.count })}</Text>
      ) : null}
      {/* A count of opens or clicks is unknown for a Contact who is not tracked (ADR 0123): it is
          left out either way, and the author sees how many. */}
      {preview.data && preview.data.unknownEngagement > 0 ? (
        <Text size="sm" c="dimmed">
          {t(($) => $.segments.previewUnknownEngagement, {
            count: preview.data.unknownEngagement,
          })}
        </Text>
      ) : null}
    </Group>
  )
}
