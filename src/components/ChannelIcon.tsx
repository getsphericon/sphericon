import { ThemeIcon, Tooltip, VisuallyHidden } from '@mantine/core'
import { IconBrandTelegram, IconMail, IconMessage } from '@tabler/icons-react'
import { useTranslation } from 'react-i18next'

import type { BroadcastChannel } from '../generated/site/types.gen.ts'

const ICONS = {
  email: IconMail,
  sms: IconMessage,
  telegram: IconBrandTelegram,
} as const satisfies Record<BroadcastChannel, unknown>

// ChannelIcon is a Channel as a dimmed icon with its name in a tooltip and, hidden, in the text: in
// a column of Channels beside names it says which one without pulling the eye from the names.
export function ChannelIcon({ channel }: { channel: BroadcastChannel }) {
  const { t } = useTranslation()
  const Icon = ICONS[channel]
  const name = t(($) => $.broadcasts.channels[channel])
  return (
    <Tooltip label={name} withArrow>
      <ThemeIcon variant="transparent" c="dimmed" size="sm">
        <Icon size={16} stroke={1.5} aria-hidden />
        <VisuallyHidden>{name}</VisuallyHidden>
      </ThemeIcon>
    </Tooltip>
  )
}
