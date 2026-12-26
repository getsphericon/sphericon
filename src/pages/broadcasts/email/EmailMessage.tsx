import { Stack, Text } from '@mantine/core'
import { useTranslation } from 'react-i18next'

import { MessageFrame } from '../../../components/MessageFrame.tsx'
import type { SiteEmailBroadcastVariant } from '../../../generated/site-orval/models.ts'
import { formatMailbox } from '../../../utils/emailAddress.ts'

// What an email Broadcast says: its sender, its subject and its body in its frame. Merge tags stay
// as written: each Recipient got their own values.
export function EmailMessage({
  content,
  fromEmail,
}: {
  content: SiteEmailBroadcastVariant
  fromEmail: string
}) {
  const { t } = useTranslation()
  const from = formatMailbox(content.fromName, fromEmail)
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
