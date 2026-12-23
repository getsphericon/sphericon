import { Button, Group, Text } from '@mantine/core'
import { useTranslation } from 'react-i18next'

import type { SegmentConditionInput } from '../../generated/site-orval/models.ts'
import { useSiteSegmentsPreview } from '../../generated/site-orval/site-segments/site-segments.ts'
import { useMutationFeedback } from '../../hooks/useMutationFeedback.ts'

export function ConditionPreview({
  workspaceId,
  condition,
}: {
  workspaceId: string
  condition: SegmentConditionInput | undefined
}) {
  const actionFeedback = useMutationFeedback()

  const { t } = useTranslation()
  // A preview changes nothing: it refreshes no query.
  const preview = useSiteSegmentsPreview({
    mutation: {
      meta: { invalidates: false },
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.alerts.segmentPreviewErrorTitle),
        ),
    },
  })

  return (
    <Group>
      <Button
        variant="default"
        size="compact-sm"
        loading={preview.isPending}
        disabled={condition === undefined}
        onClick={() => {
          if (condition) {
            preview.mutate({ workspaceId, data: { condition } })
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
