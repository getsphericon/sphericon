import { useTranslation } from 'react-i18next'

import { OneShotLinkPage } from '../../components/OneShotLinkPage.tsx'
import {
  getSiteAuthLinkedIdentityRevocationsCreateMutationKey,
  siteAuthLinkedIdentityRevocationsCreate,
} from '../../generated/site-orval/site-auth/site-auth.ts'
import { Route as signinNotMeRoute } from '../../routes/sign-in-not-me.tsx'

// Opening the link is the report of a sign-in that was not the User's.
export function SigninNotMePage() {
  const { t } = useTranslation()
  const { token = '' } = signinNotMeRoute.useSearch()

  return (
    <OneShotLinkPage
      queryKey={[...getSiteAuthLinkedIdentityRevocationsCreateMutationKey(), token]}
      send={async () => siteAuthLinkedIdentityRevocationsCreate({ token })}
      copy={{
        working: t(($) => $.signinNotMe.working),
        successTitle: t(($) => $.signinNotMe.successTitle),
        successBody: t(($) => $.signinNotMe.successBody),
        actionLabel: t(($) => $.signinNotMe.goToLogin),
        errorTitle: t(($) => $.signinNotMe.errorTitle),
        errorBody: t(($) => $.signinNotMe.errorBody),
      }}
    />
  )
}
