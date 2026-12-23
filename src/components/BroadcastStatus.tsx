import { useTranslation } from 'react-i18next'

import type { BroadcastSendState } from '../generated/site-orval/models.ts'
import { StatusIndicator } from './StatusIndicator.tsx'
import type { StatusType } from './StatusIndicator.tsx'

const SEND_STATE_TYPES: Record<BroadcastSendState, StatusType> = {
  draft: 'notStarted',
  scheduled: 'pending',
  sending: 'inProgress',
  sent: 'success',
  failed: 'error',
  cancelled: 'stopped',
}

// Where a Broadcast is in its sending, as the list and the report show it.
export function BroadcastStatus({ sendState }: { sendState: BroadcastSendState }) {
  const { t } = useTranslation()
  return (
    <StatusIndicator type={SEND_STATE_TYPES[sendState]}>
      {t(($) => $.broadcasts.status[sendState])}
    </StatusIndicator>
  )
}
