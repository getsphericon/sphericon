import { useTranslation } from 'react-i18next'

import { useSiteIntegrationsTestSend } from '../../generated/site-orval/site-integrations/site-integrations.ts'
import { useMutationFeedback } from '../../hooks/useMutationFeedback.ts'
import { useNotify } from '../../hooks/useNotify.ts'

// The test send of an email sender, its outcome a toast that says when the System sender sent it in
// the sender's place.
export function useTestSend(workspaceId: string) {
  const { t } = useTranslation()
  const notify = useNotify()
  const actionFeedback = useMutationFeedback()
  const mutation = useSiteIntegrationsTestSend({
    mutation: {
      meta: { invalidates: false },
      onSuccess: ({ from, sender }) => {
        notify({
          outcome: sender === 'system' ? 'warning' : 'success',
          title: t(($) => $.settings.sendingProviders.emailSetupDetails.testSender),
          message:
            sender === 'system'
              ? t(($) => $.settings.sendingProviders.emailSetupDetails.testSentSystem, { from })
              : t(($) => $.settings.sendingProviders.emailSetupDetails.testSent, { from }),
        })
      },
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.settings.sendingProviders.emailSetupDetails.testError),
        ),
    },
  })
  return {
    send: (integrationId: string) => mutation.mutate({ workspaceId, integrationId }),
    isPending: mutation.isPending,
  }
}
