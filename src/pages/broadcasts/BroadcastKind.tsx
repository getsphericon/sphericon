import { useTranslation } from 'react-i18next'

import type { BroadcastChannel } from '../../generated/site/types.gen.ts'
import { channelIcons } from '../../utils/channelIcons.ts'

// What a Broadcast is, as its pages' header says it after the name (docs/standards/ui.md, "Page
// header"): its Channel's icon and "Email broadcast".
export function useBroadcastKind(channel: BroadcastChannel) {
  const { t } = useTranslation()
  const Icon = channelIcons[channel]
  return { icon: <Icon size={14} aria-hidden />, label: t(($) => $.broadcasts.kinds[channel]) }
}
