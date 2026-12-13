import { Badge } from '@mantine/core'
import type { MantineSize } from '@mantine/core'
import { useTranslation } from 'react-i18next'

import type { BroadcastSendState } from '../generated/site/types.gen.ts'

const STATUS_COLORS: Record<BroadcastSendState, string> = {
  draft: 'gray',
  scheduled: 'blue',
  sending: 'yellow',
  sent: 'teal',
  failed: 'red',
  cancelled: 'orange',
}

// The status of a Broadcast, as the list and the report show it.
export function BroadcastSendStateBadge({
  sendState,
  size = 'md',
}: {
  sendState: BroadcastSendState
  size?: MantineSize
}) {
  const { t } = useTranslation()
  return (
    <Badge color={STATUS_COLORS[sendState]} variant="light" size={size}>
      {t(($) => $.broadcasts.status[sendState])}
    </Badge>
  )
}
