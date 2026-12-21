import { useTranslation } from 'react-i18next'

import { useSiteSendingDomainsVerify } from '../generated/site-orval/site-sending-domains/site-sending-domains.ts'
import { useMutationFeedback } from './useMutationFeedback.ts'
import { useNotify } from './useNotify.ts'

// useVerifySendingDomain runs the DNS check of a Sending domain and waits for it: the mutation is
// pending until the check is done, then a toast says whether the domain is verified.
export function useVerifySendingDomain() {
  const actionFeedback = useMutationFeedback()

  const { t } = useTranslation()
  const notify = useNotify()
  return useSiteSendingDomainsVerify({
    mutation: {
      onSuccess: (domain) => {
        notify(
          domain.verified
            ? {
                outcome: 'success',
                title: t(($) => $.notifications.successTitle),
                message: t(($) => $.settings.sendingDomains.verifiedNow),
              }
            : {
                outcome: 'warning',
                title: t(($) => $.settings.sendingDomains.notVerifiedTitle),
                message: t(($) => $.settings.sendingDomains.notVerifiedYet),
              },
        )
      },
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.settings.sendingDomains.verifyError),
        ),
    },
  })
}
