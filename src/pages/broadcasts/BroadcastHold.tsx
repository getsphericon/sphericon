import { Alert } from '@mantine/core'
import { useTranslation } from 'react-i18next'

import type { HoldReason } from '../../generated/site/types.gen.ts'
import { holdExplanation } from '../../utils/hold.ts'

/** Explains a held broadcast: reversible, nothing lost, and what lifts the hold. */
export function BroadcastHoldAlert({ reason }: { reason: HoldReason }) {
  const { t } = useTranslation()
  return (
    <Alert color="yellow" title={t(($) => $.broadcasts.hold.title)}>
      {holdExplanation(t, reason)} {t(($) => $.broadcasts.hold.description)}
    </Alert>
  )
}
