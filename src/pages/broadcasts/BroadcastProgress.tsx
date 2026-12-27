import { Group, Progress, Stack, Text } from '@mantine/core'
import type { TFunction } from 'i18next'
import { useTranslation } from 'react-i18next'

import type {
  SiteBroadcastLimit,
  SiteBroadcastProgress,
} from '../../generated/site-orval/models.ts'
import { useFormat } from '../../hooks/useFormat.ts'
import { minutesUntil } from '../../utils/datetime.ts'

const MINUTES_PER_HOUR = 60
const MINUTES_PER_DAY = 24 * MINUTES_PER_HOUR

// The estimate is rendered coarsely on purpose ("about 3 hours"): it is derived from a
// rate, so a precise countdown would claim more than the server knows.
function remainingText(t: TFunction, completionAt: string): string {
  const minutes = Math.round(minutesUntil(completionAt))
  if (minutes < 1) {
    return t(($) => $.broadcasts.progress.almostDone)
  }
  if (minutes < MINUTES_PER_HOUR) {
    return t(($) => $.broadcasts.progress.remainingMinutes, { count: minutes })
  }
  if (minutes < MINUTES_PER_DAY) {
    return t(($) => $.broadcasts.progress.remainingHours, {
      count: Math.round(minutes / MINUTES_PER_HOUR),
    })
  }
  return t(($) => $.broadcasts.progress.remainingDays, {
    count: Math.round(minutes / MINUTES_PER_DAY),
  })
}

// The cause line: the Send cap (the platform's) and the Provider limit (the Integration's) are
// told apart, so nobody looks for a Send cap slowdown in their provider; a Local-time schedule
// (ADR 0157) is the Recipients' own time, which no limit slows.
function limitText(t: TFunction, limitedBy: SiteBroadcastLimit): string {
  const text: Record<SiteBroadcastLimit, string> = {
    sendCap: t(($) => $.broadcasts.progress.limitedBySendCap),
    providerLimit: t(($) => $.broadcasts.progress.limitedByProviderLimit),
    localTime: t(($) => $.broadcasts.progress.limitedByLocalTime),
  }
  return text[limitedBy]
}

// What a Broadcast that has used its part of a maximum per 24 hours waits for, and about when it goes
// on (ADR 0406). The Local-time schedule has no such maximum.
function waitText(t: TFunction, limitedBy: SiteBroadcastLimit, at: string): string {
  const text: Record<SiteBroadcastLimit, string> = {
    sendCap: t(($) => $.broadcasts.progress.waitsForSendCap, { at }),
    providerLimit: t(($) => $.broadcasts.progress.waitsForProviderLimit, { at }),
    localTime: t(($) => $.broadcasts.progress.limitedByLocalTime),
  }
  return text[limitedBy]
}

interface BroadcastProgressProps {
  progress: SiteBroadcastProgress
  // The pending Recipients whose due moment is still ahead, under a Local-time schedule (ADR 0157).
  notYetDueCount?: number
}

/**
 * "Sent X of N, about H remaining" for a sending broadcast, and what slows it. While broadcasts have
 * used their part of a maximum per 24 hours the bar stands still and the text says when it goes on:
 * nothing is blocked and nobody has to act.
 */
export function BroadcastProgress({ progress, notYetDueCount = 0 }: BroadcastProgressProps) {
  const { t } = useTranslation()
  const { formatDateTime } = useFormat()
  const total = progress.processedCount + progress.remainingCount
  const percent = total === 0 ? 0 : (progress.processedCount / total) * 100

  return (
    <Stack gap="xs">
      <Group gap="xs">
        <Text size="sm">
          {t(($) => $.broadcasts.progress.summary, {
            processed: progress.processedCount,
            total,
          })}
        </Text>
        {progress.estimatedCompletionAt ? (
          <Text size="sm" c="dimmed">
            {remainingText(t, progress.estimatedCompletionAt)}
          </Text>
        ) : null}
      </Group>
      <Progress
        value={percent}
        animated={progress.remainingCount > 0 && !progress.resumesAt}
        aria-label={t(($) => $.broadcasts.progress.label)}
      />
      {notYetDueCount > 0 ? (
        <Text size="sm" c="dimmed">
          {t(($) => $.broadcasts.progress.notYetDue, { count: notYetDueCount })}
        </Text>
      ) : null}
      {progress.limitedBy ? (
        <Text size="sm" c="dimmed">
          {progress.resumesAt
            ? waitText(t, progress.limitedBy, formatDateTime(progress.resumesAt))
            : limitText(t, progress.limitedBy)}
        </Text>
      ) : null}
    </Stack>
  )
}
