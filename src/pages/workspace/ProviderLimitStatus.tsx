import { Badge, Group, Progress, Stack, Text } from '@mantine/core'
import { useTranslation } from 'react-i18next'

import type {
  ProviderLimitStatus as ProviderLimitStatusValue,
  ProviderLimitValue,
} from '../../generated/site-orval/models.ts'
import { useFormat } from '../../hooks/useFormat.ts'

function LimitLine({ label, value }: { label: string; value: ProviderLimitValue }) {
  const { t } = useTranslation()
  const { formatNumber } = useFormat()
  return (
    <Group gap="xs" wrap="nowrap">
      <Text size="sm">
        {label}:{' '}
        {value.limit === null
          ? t(($) => $.settings.connections.limit.unlimited)
          : formatNumber(value.limit)}
      </Text>
      {value.source ? (
        <Badge size="xs" variant="light" color={value.source === 'manual' ? 'blue' : 'grape'}>
          {value.source === 'manual'
            ? t(($) => $.settings.connections.limit.sourceManual)
            : t(($) => $.settings.connections.limit.sourceProvider)}
        </Badge>
      ) : null}
    </Group>
  )
}

// The effective Provider limit of a Connection (ADR 0327), where each ceiling comes from and the
// last 24 hours of usage (a bar against the daily ceiling when there is one).
export function ProviderLimitStatus({ status }: { status: ProviderLimitStatusValue }) {
  const { t } = useTranslation()
  const { formatNumber } = useFormat()
  const daily = status.perDay.limit
  return (
    <Stack gap={4}>
      <LimitLine
        label={t(($) => $.settings.connections.limit.perSecondShort)}
        value={status.perSecond}
      />
      <LimitLine label={t(($) => $.settings.connections.limit.perDayShort)} value={status.perDay} />
      <Text size="xs" c="dimmed">
        {t(($) => $.settings.connections.limit.sentLast24h)}: {formatNumber(status.sentLast24h)}
        {daily === null ? null : (
          <>
            {' / '}
            {formatNumber(daily)}
          </>
        )}
      </Text>
      {daily === null ? null : (
        <Progress
          size="xs"
          value={Math.min(100, (status.sentLast24h / daily) * 100)}
          aria-label={t(($) => $.settings.connections.limit.sentLast24h)}
        />
      )}
    </Stack>
  )
}
