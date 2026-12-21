import { Alert, Text } from '@mantine/core'
import { useTranslation } from 'react-i18next'

import type { SiteIntegrationResource } from '../../../generated/site-orval/models.ts'
import { SenderSettingsForm } from '../SenderSettingsForm.tsx'

// The form that edits a sender's own settings (its address, its From name, a generic sender's
// fields), or, for a sender whose Connection is not set, attaches one first. A sender with nothing
// to edit says so.
export function SenderEditForm({
  workspaceId,
  sender,
  close,
}: {
  workspaceId: string
  sender: SiteIntegrationResource
  close: () => void
}) {
  const { t } = useTranslation()
  if (sender.attachmentSettings) {
    return (
      <>
        <Text>{t(($) => $.settings.integrations.credentials.attachAccount)}</Text>
        <SenderSettingsForm
          workspaceId={workspaceId}
          sender={sender}
          values={{ config: { ...sender.attachmentSettings, connectionId: '' } }}
          onClose={close}
        />
      </>
    )
  }
  if (sender.editableSettings) {
    return (
      <SenderSettingsForm
        workspaceId={workspaceId}
        sender={sender}
        values={sender.editableSettings}
        onClose={close}
      />
    )
  }
  return <Alert>{t(($) => $.settings.integrations.credentials.unavailable)}</Alert>
}
