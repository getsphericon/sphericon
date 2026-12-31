import { Text } from '@mantine/core'
import { Trans, useTranslation } from 'react-i18next'

import type { SiteWorkspaceResource } from '../../generated/site-orval/models.ts'
import { Route as privacyRoute } from '../../routes/workspaces/$workspaceId/settings/privacy.tsx'
import { can } from '../../utils/permissions.ts'
import { confirmationEmailAnchor, verifiedAddressAnchor } from '../../utils/settingAnchors.ts'
import { AnchorLink } from '../RouterLink.tsx'

// VerifiedAddressHint says, before the first marketing email, whom it does not reach while the verified
// address rule is on (ADR 0428) and what to do: the first Contact is often the author's own, added by
// hand and so not verified. Only one who may change the Workspace gets the links to its settings.
export function VerifiedAddressHint({ workspace }: { workspace: SiteWorkspaceResource }) {
  const { t } = useTranslation()
  if (!workspace.requireVerifiedAddress) {
    return null
  }
  const setting = (hash: string) => (
    <AnchorLink to={privacyRoute.to} params={{ workspaceId: workspace.id }} hash={hash} size="sm" />
  )
  return (
    <>
      <Text size="sm" c="dimmed">
        {t(($) => $.verifiedAddressHint.text)}
      </Text>
      {can(workspace, 'workspace:update') && (
        <Text size="sm" c="dimmed">
          <Trans
            t={t}
            i18nKey={($) => $.verifiedAddressHint.settings}
            components={{
              emailLink: setting(confirmationEmailAnchor),
              ruleLink: setting(verifiedAddressAnchor),
            }}
          />
        </Text>
      )}
    </>
  )
}
