import { Button, Group, Skeleton, Stack, Text } from '@mantine/core'
import type { ReactNode } from 'react'
import { useTranslation } from 'react-i18next'

import { QueryBoundary } from './QueryBoundary.tsx'

// ReviewConfirmation is the last look before a move arms what it reviews (ADR 0132): a Broadcast's
// Schedule or Send now, an Automation's or a Rule's Publish. It shows what confirming does, what the
// move reaches (`summary`: a Broadcast's recipients), the review (`review`, a component that reads
// it and renders ReviewBlock) under a boundary of its own, then whatever else warns (`children`: the
// Content checks, ADR 0188). A slow or failed read never holds the confirm button back: confirm and
// Cancel stay outside every boundary. Only a move the review says would be refused (`confirmDisabled`,
// ADR 0272) is not offered.
export function ReviewConfirmation({
  consequence,
  summary,
  review,
  children,
  confirmLabel,
  pending = false,
  confirmDisabled = false,
  onConfirm,
  onCancel,
}: {
  consequence?: string | undefined
  summary?: ReactNode
  review: ReactNode
  children?: ReactNode
  confirmLabel: string
  // The move is under way: the confirm button waits, so it is not made twice.
  pending?: boolean
  // The move would be refused as it is (a Broadcast's review lists why): confirm is not offered.
  confirmDisabled?: boolean
  onConfirm: () => void
  onCancel: () => void
}) {
  const { t } = useTranslation()
  return (
    <Stack>
      {consequence !== undefined && <Text>{consequence}</Text>}
      {summary}
      <QueryBoundary fallback={<Skeleton height={80} />} errorTitle={t(($) => $.review.readError)}>
        {review}
      </QueryBoundary>
      {children}
      <Group justify="flex-end">
        <Button variant="default" onClick={onCancel}>
          {t(($) => $.actions.cancel)}
        </Button>
        <Button loading={pending} disabled={confirmDisabled} onClick={onConfirm}>
          {confirmLabel}
        </Button>
      </Group>
    </Stack>
  )
}
