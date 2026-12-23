import { useTranslation } from 'react-i18next'

import { StatusIndicator } from './StatusIndicator.tsx'

// The compact "on hold" marker of a held Broadcast's row, beside its send state, wherever a list
// of Broadcasts shows one.
export function BroadcastHoldStatus() {
  const { t } = useTranslation()
  return <StatusIndicator type="warning">{t(($) => $.broadcasts.hold.badge)}</StatusIndicator>
}
