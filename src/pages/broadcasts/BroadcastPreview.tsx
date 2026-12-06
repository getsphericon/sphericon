import { Button, Modal, Paper, Stack, Text } from '@mantine/core'
import { useDisclosure } from '@mantine/hooks'
import { IconEye } from '@tabler/icons-react'
import { useTranslation } from 'react-i18next'

import { headerControl } from '../../components/headerControl.ts'
import { MessageFrame } from '../../components/MessageFrame.tsx'
import { TelegramPreview } from '../../components/telegram/TelegramPreview.tsx'
import type { SiteBroadcastContent } from '../../generated/site/types.gen.ts'

// An SMS as a bubble of its text, its lines kept.
function SmsText({ text }: { text: string }) {
  return (
    <Paper withBorder radius="md" p="sm" maw={360}>
      <Text size="sm">
        {text.split('\n').flatMap((line, i) =>
          // oxlint-disable-next-line react/no-array-index-key -- the lines are only read, in their order, and two may be alike
          i === 0 ? [line] : [<br key={i} />, line],
        )}
      </Text>
    </Paper>
  )
}

// What the Broadcast says, in the shape of its Channel. Merge tags stay as written: each Recipient
// got their own values.
function BroadcastMessage({ content }: { content: SiteBroadcastContent }) {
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
  return <SmsText text={content.text} />
}

// A Broadcast past its draft is not edited, so its page shows what it sends where a draft's has
// Edit (docs/standards/ui.md, "Page header").
export function BroadcastPreviewButton({ content }: { content: SiteBroadcastContent }) {
  const { t } = useTranslation()
  const [opened, { open, close }] = useDisclosure(false)
  return (
    <>
      <Button {...headerControl} leftSection={<IconEye size={14} aria-hidden />} onClick={open}>
        {t(($) => $.broadcastPreview.action)}
      </Button>
      <Modal opened={opened} onClose={close} size="xl" title={t(($) => $.broadcastPreview.title)}>
        <Stack gap="xs">
          <BroadcastMessage content={content} />
          {content.channel === 'telegram' ? null : (
            <Text size="sm" c="dimmed">
              {t(($) => $.broadcastPreview.mergeTags)}
            </Text>
          )}
        </Stack>
      </Modal>
    </>
  )
}
