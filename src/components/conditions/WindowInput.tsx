import { NumberInput, Text } from '@mantine/core'
import { useTranslation } from 'react-i18next'

import { NUMBER_WIDTH, typed } from './numberInput.ts'

interface WindowInputProps {
  // The least window the contract takes for the test (least in numberInput.ts).
  least: { min?: number }
  days: number | undefined
  error: string | undefined
  onChange: (days: number | undefined) => void
}

// WindowInput is the window of an event or order test in days back from now, blank for all time,
// as the end of its editor's phrase: "in the last 14 days", and ∞ where the window is blank.
export function WindowInput({ least, days, error, onChange }: WindowInputProps) {
  const { t } = useTranslation()
  return (
    <>
      <Text size="xs" c="dimmed">
        {t(($) => $.segments.eventWindowLead)}
      </Text>
      <NumberInput
        size="xs"
        w={NUMBER_WIDTH}
        hideControls
        aria-label={t(($) => $.segments.eventWindowLabel)}
        placeholder={t(($) => $.segments.eventWindowEver)}
        {...least}
        allowDecimal={false}
        allowNegative={false}
        value={days ?? ''}
        error={error}
        onChange={(input) => onChange(typed(input))}
      />
      <Text size="xs" c="dimmed">
        {t(($) => $.segments.eventWindowDays, { count: days ?? 0 })}
      </Text>
    </>
  )
}
