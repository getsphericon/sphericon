import { useTranslation } from 'react-i18next'

import { pageKind } from '../../components/resourceKind.tsx'
import type { BroadcastChannel } from '../../generated/site-orval/models.ts'
import { channelIcons } from '../../utils/channelIcons.ts'

// What a Broadcast is, as its pages' header says it after the name (docs/standards/ui.md, "Page
// header"): its Channel's icon and "Email broadcast".
export function useBroadcastKind(channel: BroadcastChannel) {
  const { t } = useTranslation()
  return pageKind(
    channelIcons[channel],
    t(($) => $.broadcasts.kinds[channel]),
  )
}
