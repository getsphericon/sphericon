import { Alert, Button, Group, Stack, Text } from '@mantine/core'
import { useTranslation } from 'react-i18next'

import type {
  HoldReason,
  SiteBroadcastFields,
  SiteBroadcastState,
} from '../../generated/site-orval/models.ts'
import { useFormat } from '../../hooks/useFormat.ts'
import { holdExplanation } from '../../utils/hold.ts'
import { useContinueBroadcast } from './continueBroadcast.tsx'

/** Explains a held broadcast: reversible, nothing lost, and what lifts the hold. */
export function BroadcastHoldAlert({ reason }: { reason: HoldReason }) {
  const { t } = useTranslation()
  return (
    <Alert color="yellow" title={t(($) => $.broadcasts.hold.title)}>
      {holdExplanation(t, reason)} {t(($) => $.broadcasts.hold.description)}
    </Alert>
  )
}

/** The figures behind a Broadcast Hold that a member can continue. */
function ReviewHoldAlert({
  reason,
  refused,
  since,
  sent,
  left,
  onContinue,
}: {
  reason: 'high_bounces' | 'content_refused'
  refused: number
  since?: string | undefined
  sent: number
  left: number
  onContinue: () => void
}) {
  const { t } = useTranslation()
  return (
    <Alert
      color="yellow"
      title={
        reason === 'content_refused'
          ? t(($) => $.broadcasts.contentHold.title)
          : t(($) => $.broadcasts.bounceHold.title)
      }
    >
      <Stack gap="xs">
        <Text size="sm">
          {reason === 'content_refused'
            ? t(($) => $.broadcasts.contentHold.description, { refused, sent, left })
            : t(($) => $.broadcasts.bounceHold.description, { hardBounces: refused, sent, left })}
        </Text>
        {since && (
          <Text size="sm">{t(($) => $.broadcasts.contentHold.since, { date: since })}</Text>
        )}
        <Group gap="xs">
          <Button size="xs" onClick={onContinue}>
            {t(($) => $.broadcasts.bounceHold.continue)}
          </Button>
        </Group>
      </Stack>
    </Alert>
  )
}

export function BroadcastReportHold({
  workspaceId,
  broadcast,
  hardBounces,
  contentRefusals,
  contentHeldAt,
  sent,
  left,
}: {
  workspaceId: string
  broadcast: SiteBroadcastState & Pick<SiteBroadcastFields, 'name'>
  hardBounces: number | undefined
  contentRefusals: number | undefined
  contentHeldAt: string | undefined
  sent: number
  left: number
}) {
  const { formatDateTime } = useFormat()
  const continueBroadcast = useContinueBroadcast(workspaceId)
  const reason = broadcast.holdReason
  if (reason === 'high_bounces' || reason === 'content_refused') {
    const contentRefused = reason === 'content_refused'
    return (
      <ReviewHoldAlert
        reason={reason}
        refused={(contentRefused ? contentRefusals : hardBounces) ?? 0}
        since={contentHeldAt ? formatDateTime(contentHeldAt) : undefined}
        sent={sent}
        left={left}
        onContinue={() =>
          continueBroadcast({
            id: broadcast.id,
            name: broadcast.name,
            revision: broadcast.revision,
            left,
            contentRefused,
          })
        }
      />
    )
  }
  return reason && <BroadcastHoldAlert reason={reason} />
}
