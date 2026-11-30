import { useDisclosure } from '@mantine/hooks'
import { useTranslation } from 'react-i18next'

import { AddButton } from '../../../components/PageHeader.tsx'
import { Route as webhooksRoute } from '../../../routes/workspaces/$workspaceId/settings/webhooks.tsx'
import { can } from '../../../utils/permissions.ts'
import { WebhooksSection } from '../WebhooksSection.tsx'
import { SettingsFrame } from './SettingsFrame.tsx'

// Webhook secrets are read only with webhooks:manage, so anyone without it sees the title and no
// section.
export function WebhooksPage() {
  const { t } = useTranslation()
  const { workspaceId } = webhooksRoute.useParams()

  const [opened, { open, close }] = useDisclosure(false)
  return (
    <SettingsFrame
      workspaceId={workspaceId}
      title={t(($) => $.settings.nav.webhooks)}
      renderAdd={(workspace) =>
        can(workspace, 'webhooks:manage') && (
          <AddButton label={t(($) => $.settings.webhooks.create)} onClick={open} />
        )
      }
    >
      {(workspace) =>
        can(workspace, 'webhooks:manage') ? (
          <WebhooksSection workspaceId={workspace.id} createOpened={opened} closeCreate={close} />
        ) : null
      }
    </SettingsFrame>
  )
}
