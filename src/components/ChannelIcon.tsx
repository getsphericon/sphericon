import { ThemeIcon, Tooltip, VisuallyHidden } from '@mantine/core'
import { useTranslation } from 'react-i18next'

import type { BroadcastChannel } from '../generated/site-orval/models.ts'
import { channelIcons } from '../utils/channelIcons.ts'
import { Icon } from './Icon.tsx'

// ChannelIcon is a Channel as a dimmed icon with its name in a tooltip and, hidden, in the text: in
// a column of Channels beside names it says which one without pulling the eye from the names.
export function ChannelIcon({ channel }: { channel: BroadcastChannel }) {
  const { t } = useTranslation()
  const Glyph = channelIcons[channel]
  const name = t(($) => $.broadcasts.channels[channel])
  return (
    <Tooltip label={name}>
      <ThemeIcon variant="transparent" c="dimmed" size="sm">
        <Icon icon={Glyph} />
        <VisuallyHidden>{name}</VisuallyHidden>
      </ThemeIcon>
    </Tooltip>
  )
}
