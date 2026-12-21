import { useTranslation } from 'react-i18next'

import { OneShotLinkPage } from '../../components/OneShotLinkPage.tsx'
import {
  getSiteAuthEmailChangeConfirmationsCreateMutationKey,
  siteAuthEmailChangeConfirmationsCreate,
} from '../../generated/site-orval/site-auth/site-auth.ts'
import { Route as confirmEmailChangeRoute } from '../../routes/confirm-email-change.tsx'

// Opening the link is the confirmation of the new address.
export function ConfirmEmailChangePage() {
  const { t } = useTranslation()
  const { token = '' } = confirmEmailChangeRoute.useSearch()

  return (
    <OneShotLinkPage
      queryKey={[...getSiteAuthEmailChangeConfirmationsCreateMutationKey(), token]}
      send={async () => siteAuthEmailChangeConfirmationsCreate({ token })}
      copy={{
        working: t(($) => $.confirmEmailChange.verifying),
        successTitle: t(($) => $.confirmEmailChange.successTitle),
        successBody: t(($) => $.confirmEmailChange.successBody),
        actionLabel: t(($) => $.confirmEmailChange.goToLogin),
        errorTitle: t(($) => $.confirmEmailChange.errorTitle),
        errorBody: t(($) => $.confirmEmailChange.errorBody),
      }}
    />
  )
}
