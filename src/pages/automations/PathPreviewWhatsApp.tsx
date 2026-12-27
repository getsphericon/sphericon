import { Stack, Text } from '@mantine/core'
import { compact } from 'es-toolkit'
import { useTranslation } from 'react-i18next'

import { ApiErrorAlert } from '../../components/ApiErrorAlert.tsx'
import { CodeBlock } from '../../components/CodeBlock.tsx'
import { BlockSkeleton } from '../../components/Skeletons.tsx'
import { WhatsAppMessage } from '../../components/whatsapp/WhatsAppMessage.tsx'
import { takesValues } from '../../components/whatsapp/whatsappTemplate.ts'
import type { PathPreviewWhatsApp as Message } from '../../generated/site-orval/models.ts'
import { useSiteIntegrationsListWhatsAppTemplates } from '../../generated/site-orval/site-integrations/site-integrations.ts'

// The WhatsApp message of a previewed Step: its values written into the template's text, which Meta
// keeps and is read here. Without that text (no Integration, Meta did not answer, the template is not
// offered any more or takes other values now) it is the template's name and the values alone.
export function PathPreviewWhatsApp({
  workspaceId,
  message,
}: {
  workspaceId: string
  message: Message
}) {
  const { t } = useTranslation()
  const { integrationId, templateName: name, templateLanguage: language } = message
  const templates = useSiteIntegrationsListWhatsAppTemplates(workspaceId, integrationId ?? '', {
    query: { enabled: integrationId !== undefined },
  })
  if (templates.isLoading) {
    return <BlockSkeleton />
  }
  const template = templates.data?.items.find(
    (item) => item.name === name && item.language === language,
  )
  if (template && takesValues(template, message)) {
    return <WhatsAppMessage template={template} values={message} />
  }
  const values = compact([
    message.headerText,
    message.headerMediaUrl,
    ...message.body,
    ...message.buttons,
  ])
  return (
    <Stack gap={4}>
      {templates.isError ? (
        <ApiErrorAlert error={templates.error} title={t(($) => $.whatsappEditor.loadFailedTitle)} />
      ) : null}
      <Text size="sm">
        {templates.isSuccess && !template
          ? t(($) => $.whatsappEditor.unavailable, { name, language })
          : `${name} (${language})`}
      </Text>
      {values.length > 0 ? <CodeBlock>{values.join('\n')}</CodeBlock> : null}
    </Stack>
  )
}
