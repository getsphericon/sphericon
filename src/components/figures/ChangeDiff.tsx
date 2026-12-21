import { Stat } from '@mantine/core'
import { useTranslation } from 'react-i18next'

import { useFormat } from '../../hooks/useFormat.ts'
import type { Change } from '../../utils/change.ts'
import { numberFormat } from '../../utils/intlFormats.ts'
import { formatPercent } from '../../utils/percent.ts'

// A change from the period before as Mantine's `Stat.Diff`, inside a `Stat`: green while it is
// good, red while it is bad (`adverse` turns a rise bad), dimmed while it is none or has no good
// direction (`neutral`). Its direction is also an arrow and a hidden word, so colour is not the only
// signal. The figure is the number of the change; the text is formatted here, in the locale.
export function ChangeDiff({
  change,
  adverse = false,
  neutral = false,
}: {
  change: Change | null
  adverse?: boolean
  neutral?: boolean
}) {
  const { t } = useTranslation()
  const { locale } = useFormat()
  if (change === null) {
    return null
  }
  const signed = (value: number) =>
    numberFormat(locale, { maximumFractionDigits: 1, signDisplay: 'exceptZero' }).format(value)
  let positiveDirection: 'up' | 'down' | 'none' = adverse ? 'down' : 'up'
  if (neutral) {
    positiveDirection = 'none'
  }
  return (
    <Stat.Diff
      value={change.value}
      positiveDirection={positiveDirection}
      formatter={(value) =>
        change.points
          ? t(($) => $.figureChange.points, { change: signed(value) })
          : formatPercent(value, locale, 'exceptZero')
      }
      labels={{
        increase: t(($) => $.figureChange.increase),
        decrease: t(($) => $.figureChange.decrease),
        neutral: t(($) => $.figureChange.none),
      }}
    />
  )
}
