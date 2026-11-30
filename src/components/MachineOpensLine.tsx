import { Text } from '@mantine/core'
import { useTranslation } from 'react-i18next'

import type { OpenCount } from '../generated/site/types.gen.ts'
import { OpenFigure } from './OpenFigure.tsx'

export function MachineOpensLine({
  figure,
  eventsRetentionDays,
}: {
  figure: OpenCount | null
  eventsRetentionDays: number
}) {
  const { t } = useTranslation()
  const unavailable =
    eventsRetentionDays === 0
      ? t(($) => $.openFigure.historicalTrackingUnavailable)
      : t(($) => $.openFigure.unavailable)
  return (
    <Text size="xs" c="dimmed">
      <span>{t(($) => $.openFigure.machineOpens)}</span>{' '}
      {figure === null ? unavailable : <OpenFigure figure={figure} />}{' '}
      <span>
        {eventsRetentionDays === 0
          ? t(($) => $.openFigure.retainedForever)
          : t(($) => $.openFigure.retainedDays, { count: eventsRetentionDays })}
      </span>
    </Text>
  )
}
