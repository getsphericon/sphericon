import type { AnyFormApi } from '@tanstack/react-form'
import { useTranslation } from 'react-i18next'

import type { SiteStartConnectionOAuthInput } from '../../../../generated/site-orval/models.ts'
import { useSiteConnectionsCreateOAuthAttempt } from '../../../../generated/site-orval/site-connections/site-connections.ts'
import { useMutationFeedback } from '../../../../hooks/useMutationFeedback.ts'
import { rememberStoreOAuth } from '../../../../utils/storeOAuth.ts'
import type { AccountPage } from '../../../../utils/storeOAuth.ts'

// What a new Connection's form holds after a return without an authorization. No credentials.
export interface AuthorizationDraft {
  name: string
  account: string
}

// Starts an authorization at the Provider: keeps in this tab where the return leads, then leaves for
// the Provider. `form` is where a refusal of a field is shown.
export function useStartAuthorization({
  workspaceId,
  page,
  form,
}: {
  workspaceId: string
  page?: AccountPage | undefined
  form?: AnyFormApi
}) {
  const actionFeedback = useMutationFeedback()
  const { t } = useTranslation()
  const attempt = useSiteConnectionsCreateOAuthAttempt({
    mutation: {
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.settings.connectionOAuth.error),
          form,
        ),
    },
  })
  // Callbacks of the call: a form or page that is gone does not send the person to the Provider.
  const leave = (draft: AuthorizationDraft | undefined) => ({
    onSuccess: (
      { authorizationUrl }: { authorizationUrl: string },
      { data }: { data: SiteStartConnectionOAuthInput },
    ) => {
      rememberStoreOAuth(workspaceId, authorizationUrl, {
        providerId: data.providerId,
        ...(page && { page }),
        ...(draft && { draft }),
      })
      window.location.assign(authorizationUrl)
    },
  })
  return {
    isPending: attempt.isPending,
    isSuccess: attempt.isSuccess,
    start: (data: SiteStartConnectionOAuthInput) =>
      attempt.mutate({ workspaceId, data }, leave(undefined)),
    startAndWait: async (data: SiteStartConnectionOAuthInput, draft?: AuthorizationDraft) => {
      await attempt.mutateAsync({ workspaceId, data }, leave(draft))
    },
  }
}
