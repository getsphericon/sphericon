import { Alert, Text } from '@mantine/core'
import { useTranslation } from 'react-i18next'

import { AnchorLink } from '../../components/RouterLink.tsx'
import type { SiteOnsiteFormAfterSubmit } from '../../generated/site-orval/models.ts'
import { Route as privacyRoute } from '../../routes/workspaces/$workspaceId/settings/privacy.tsx'
import { verifiedAddressAnchor } from '../../utils/settingAnchors.ts'

// AfterSubmit says what follows a submit of a form that asks for an email (ADR 0428): whom the
// Workspace asks to confirm the address and whether the "check your inbox" block shows, with a link to
// the setting that decides it. It warns of an email the success step does not mention.
export function AfterSubmit({
  workspaceId,
  afterSubmit: { confirmationEmail, checkInbox },
}: {
  workspaceId: string
  afterSubmit: SiteOnsiteFormAfterSubmit
}) {
  const { t } = useTranslation()
  const link = (
    <AnchorLink
      to={privacyRoute.to}
      params={{ workspaceId }}
      hash={verifiedAddressAnchor}
      fz="inherit"
    >
      {t(($) => $.onsiteForms.afterSubmit.setting)}
    </AnchorLink>
  )
  if (confirmationEmail && !checkInbox) {
    return (
      <Alert color="yellow" variant="light">
        {t(($) => $.onsiteForms.afterSubmit.unsaid)} {link}
      </Alert>
    )
  }
  const unconfirmed = checkInbox
    ? t(($) => $.onsiteForms.afterSubmit.hidden)
    : t(($) => $.onsiteForms.afterSubmit.unconfirmed)
  return (
    <Text size="sm">
      {confirmationEmail ? t(($) => $.onsiteForms.afterSubmit.confirmed) : unconfirmed} {link}
    </Text>
  )
}
