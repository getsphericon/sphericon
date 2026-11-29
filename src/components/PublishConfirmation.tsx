import { Button, Group, Skeleton, Stack, Text } from '@mantine/core'
import type { ReactNode } from 'react'
import { useTranslation } from 'react-i18next'

import { QueryBoundary } from './QueryBoundary.tsx'

// PublishConfirmation is the last look before an Automation's or a Rule's Publish arms its draft
// (ADR 0132): what confirming does, the review of the draft (`review`, a component that reads it
// and renders ReviewBlock) under a boundary of its own, then whatever else warns (an Automation's
// Content checks, ADR 0188). Nothing in it blocks: Publish and Cancel stay outside every boundary,
// so a slow or failed review never holds the confirm button back.
export function PublishConfirmation({
  consequence,
  review,
  children,
  onConfirm,
  onCancel,
}: {
  consequence: string
  review: ReactNode
  children?: ReactNode
  onConfirm: () => void
  onCancel: () => void
}) {
  const { t } = useTranslation()
  return (
    <Stack>
      <Text>{consequence}</Text>
      <QueryBoundary fallback={<Skeleton height={80} />} errorTitle={t(($) => $.review.readError)}>
        {review}
      </QueryBoundary>
      {children}
      <Group justify="flex-end">
        <Button variant="default" onClick={onCancel}>
          {t(($) => $.actions.cancel)}
        </Button>
        <Button onClick={onConfirm}>{t(($) => $.draft.publish)}</Button>
      </Group>
    </Stack>
  )
}
