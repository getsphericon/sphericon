import { useTranslation } from 'react-i18next'

import { OneShotLinkPage } from '../../components/OneShotLinkPage.tsx'
import { siteAuthEmailChangeReversalsCreateMutationKey } from '../../generated/site/@tanstack/react-query.gen.ts'
import { siteAuthEmailChangeReversalsCreate } from '../../generated/site/sdk.gen.ts'
import { Route as forgotPasswordRoute } from '../../routes/forgot-password.tsx'
import { Route as undoEmailChangeRoute } from '../../routes/undo-email-change.tsx'

// Opening the link is the recovery of the former login address.
export function UndoEmailChangePage() {
  const { t } = useTranslation()
  const { token = '' } = undoEmailChangeRoute.useSearch()

  return (
    <OneShotLinkPage
      queryKey={siteAuthEmailChangeReversalsCreateMutationKey({ body: { token } })}
      send={async () => siteAuthEmailChangeReversalsCreate({ body: { token }, throwOnError: true })}
      successRoute={forgotPasswordRoute.to}
      copy={{
        working: t(($) => $.undoEmailChange.working),
        successTitle: t(($) => $.undoEmailChange.successTitle),
        successBody: t(($) => $.undoEmailChange.successBody),
        actionLabel: t(($) => $.undoEmailChange.actionLabel),
        errorTitle: t(($) => $.signinNotMe.errorTitle),
        errorBody: t(($) => $.signinNotMe.errorBody),
      }}
    />
  )
}
