import { useTranslation } from 'react-i18next'

import { Route as privacyRoute } from '../routes/workspaces/$workspaceId/settings/privacy.tsx'
import { WorkspaceSettingNotice } from './WorkspaceSettingNotice.tsx'

interface ConsentStatementNoticeProps {
  workspaceId: string
}

// ConsentStatementNotice is the Content check of the Workspace's missing Consent statement (ADR
// 0268): marketing email is not scheduled, sent or published until an Owner or Admin states that the
// list agreed to receive it.
export function ConsentStatementNotice({ workspaceId }: ConsentStatementNoticeProps) {
  const { t } = useTranslation()
  return (
    <WorkspaceSettingNotice
      workspaceId={workspaceId}
      missing={(workspace) => workspace.consentStatementRequired}
      text={t(($) => $.consentStatementNotice.text)}
      to={privacyRoute.to}
      link={t(($) => $.consentStatementNotice.link)}
      loadError={t(($) => $.consentStatementNotice.loadError)}
    />
  )
}
