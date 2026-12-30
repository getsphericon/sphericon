import { useTranslation } from 'react-i18next'

import { Route as generalRoute } from '../routes/workspaces/$workspaceId/settings/_general/index.tsx'
import { WorkspaceSettingNotice } from './WorkspaceSettingNotice.tsx'

interface PostalAddressNoticeProps {
  workspaceId: string
}

// PostalAddressNotice is the Content check of the Workspace's missing postal address (ADR 0156,
// ADR 0130): marketing email is not scheduled, sent or published without one.
export function PostalAddressNotice({ workspaceId }: PostalAddressNoticeProps) {
  const { t } = useTranslation()
  return (
    <WorkspaceSettingNotice
      workspaceId={workspaceId}
      missing={(workspace) => workspace.postalAddress === null}
      text={t(($) => $.postalAddressNotice.text)}
      to={generalRoute.to}
      link={t(($) => $.postalAddressNotice.link)}
      loadError={t(($) => $.postalAddressNotice.loadError)}
    />
  )
}
