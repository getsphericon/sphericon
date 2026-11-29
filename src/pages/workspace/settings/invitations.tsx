import { useTranslation } from 'react-i18next'

import { Route as route } from '../../../routes/workspaces/$workspaceId/settings/team_/invitations.tsx'
import { InvitationsSection } from '../InvitationsSection.tsx'
import { SettingsFrame } from './SettingsFrame.tsx'
export function InvitationsPage() {
  const { workspaceId } = route.useParams()
  const { t } = useTranslation()
  return (
    <SettingsFrame workspaceId={workspaceId} title={t(($) => $.settings.members.invitationsTitle)}>
      {(workspace) => <InvitationsSection workspace={workspace} />}
    </SettingsFrame>
  )
}
