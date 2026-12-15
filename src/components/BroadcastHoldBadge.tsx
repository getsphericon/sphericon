import { Badge } from '@mantine/core'
import type { MantineSize } from '@mantine/core'
import { useTranslation } from 'react-i18next'

// The compact "on hold" marker of a held Broadcast's row, beside its send state, wherever a list
// of Broadcasts shows one.
export function BroadcastHoldBadge({ size = 'md' }: { size?: MantineSize }) {
  const { t } = useTranslation()
  return (
    <Badge color="orange" variant="light" size={size}>
      {t(($) => $.broadcasts.hold.badge)}
    </Badge>
  )
}
