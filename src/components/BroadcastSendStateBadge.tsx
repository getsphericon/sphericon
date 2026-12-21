import { Badge } from '@mantine/core'
import type { MantineSize } from '@mantine/core'
import { useTranslation } from 'react-i18next'

import type { BroadcastSendState } from '../generated/site-orval/models.ts'

const SEND_STATE_COLORS: Record<BroadcastSendState, string> = {
  draft: 'gray',
  scheduled: 'blue',
  sending: 'yellow',
  sent: 'teal',
  failed: 'red',
  cancelled: 'orange',
}

// Where a Broadcast is in its sending, as the list and the report show it.
export function BroadcastSendStateBadge({
  sendState,
  size = 'md',
}: {
  sendState: BroadcastSendState
  size?: MantineSize
}) {
  const { t } = useTranslation()
  return (
    <Badge color={SEND_STATE_COLORS[sendState]} variant="light" size={size}>
      {t(($) => $.broadcasts.status[sendState])}
    </Badge>
  )
}
