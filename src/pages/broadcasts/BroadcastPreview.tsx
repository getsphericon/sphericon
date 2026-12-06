import { Button, Modal, Stack, Text } from '@mantine/core'
import { useDisclosure } from '@mantine/hooks'
import { IconEye } from '@tabler/icons-react'
import type { ReactNode } from 'react'
import { useTranslation } from 'react-i18next'

import { headerControl } from '../../components/headerControl.ts'
import { MessageFrame } from '../../components/MessageFrame.tsx'
import { TelegramPreview } from '../../components/telegram/TelegramPreview.tsx'
import type { SiteBroadcastContent } from '../../generated/site/types.gen.ts'

// What an email or Telegram Broadcast says, in the shape of its Channel. Merge tags stay as
// written: each Recipient got their own values. An SMS Broadcast is shown on its own report
// (ADR 0210), never here.
export function BroadcastMessage({ content }: { content: SiteBroadcastContent }) {
  const { t } = useTranslation()
  if (content.channel === 'email') {
    const from = content.fromName ? `${content.fromName} <${content.fromEmail}>` : content.fromEmail
    return (
      <Stack gap="xs">
        <Text size="sm">
          {t(($) => $.broadcastPreview.from, {
            from: from || t(($) => $.broadcastPreview.fromDefault),
          })}
        </Text>
        <Text size="sm">{t(($) => $.broadcastReport.subject, { subject: content.subject })}</Text>
        <MessageFrame html={content.body} title={t(($) => $.broadcastPreview.emailTitle)} />
      </Stack>
    )
  }
  if (content.channel === 'telegram') {
    return <TelegramPreview content={content} />
  }
  return null
}

// A Broadcast past its draft is not edited, so its page shows what it sends where a draft's has
// Edit (docs/standards/ui.md, "Page header"): the Channel's message (`children`), and under it, on a
// Channel whose message keeps its merge tags as written, a line that says so.
export function BroadcastPreviewButton({
  mergeTags,
  children,
}: {
  mergeTags: boolean
  children: ReactNode
}) {
  const { t } = useTranslation()
  const [opened, { open, close }] = useDisclosure(false)
  return (
    <>
      <Button {...headerControl} leftSection={<IconEye size={14} aria-hidden />} onClick={open}>
        {t(($) => $.broadcastPreview.action)}
      </Button>
      <Modal opened={opened} onClose={close} size="xl" title={t(($) => $.broadcastPreview.title)}>
        <Stack gap="xs">
          {children}
          {mergeTags ? (
            <Text size="sm" c="dimmed">
              {t(($) => $.broadcastPreview.mergeTags)}
            </Text>
          ) : null}
        </Stack>
      </Modal>
    </>
  )
}
