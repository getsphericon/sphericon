import { Stack, Text } from '@mantine/core'
import { useCountdown } from '@mantine/hooks'
import { useTranslation } from 'react-i18next'

import { RelativeTime } from '../../../components/RelativeTime.tsx'
import type { SiteEventSourcePreviousKey } from '../../../generated/site-orval/models.ts'
import { useFormat } from '../../../hooks/useFormat.ts'

export function PreviousKeyMetadata({ previousKey }: { previousKey: SiteEventSourcePreviousKey }) {
  const { t } = useTranslation()
  const { formatDuration } = useFormat()
  const { count } = useCountdown({ targetDate: previousKey.expiresAt, interval: 60_000 })
  return (
    <Stack gap="xs">
      <Text size="sm" variant="strong">
        {t(($) => $.settings.eventSources.previousKeyPrefix, { prefix: previousKey.prefix })}
      </Text>
      <Text size="sm">
        {t(($) => $.settings.eventSources.keyIssued)} <RelativeTime value={previousKey.issuedAt} />
      </Text>
      <Text size="sm">
        {t(($) => $.settings.eventSources.overlapRemaining, {
          duration: formatDuration(Math.ceil(count / 1000)),
        })}
      </Text>
      <Text size="sm">
        {previousKey.lastUsedAt === null ? (
          t(($) => $.settings.eventSources.keyNotUsed)
        ) : (
          <>
            {t(($) => $.settings.eventSources.keyLastUsed)}{' '}
            <RelativeTime value={previousKey.lastUsedAt} />
          </>
        )}
      </Text>
    </Stack>
  )
}
