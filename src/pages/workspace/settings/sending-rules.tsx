import { Stack } from '@mantine/core'
import { useTranslation } from 'react-i18next'

import { Route as sendingRulesRoute } from '../../../routes/workspaces/$workspaceId/settings/sending-rules.tsx'
import { SendCapSection } from '../SendCapSection.tsx'
import { SendingRulesSection } from './SendingRulesSection.tsx'
import { SettingsFrame } from './SettingsFrame.tsx'

// What limits every send of the Workspace. The Send cap counts the sends of every Channel (ADR 0067),
// so it sits beside the Sending rules, which hold across Channels too, not on one Channel's page.
export function SendingRulesPage() {
  const { t } = useTranslation()
  const { workspaceId } = sendingRulesRoute.useParams()

  return (
    <SettingsFrame workspaceId={workspaceId} title={t(($) => $.settings.sendingRules.title)}>
      {(workspace) => (
        <Stack gap="xl">
          <SendingRulesSection workspace={workspace} />
          <SendCapSection sendCap={workspace.sendCap} />
        </Stack>
      )}
    </SettingsFrame>
  )
}
