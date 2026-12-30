import type { AnyFormApi } from '@tanstack/react-form'
import { useTranslation } from 'react-i18next'

import type { SiteStartConnectionOAuthInput } from '../../../../generated/site-orval/models.ts'
import { useSiteConnectionsCreateOAuthAttempt } from '../../../../generated/site-orval/site-connections/site-connections.ts'
import { useMutationFeedback } from '../../../../hooks/useMutationFeedback.ts'
import { rememberOAuthDraft } from '../../../../utils/oauthDraft.ts'
import type { OAuthDraft } from '../../../../utils/oauthDraft.ts'

// Starts an authorization at the Provider: keeps in this tab what was typed for a new Connection, then
// leaves for the Provider. `form` is where a refusal of a field is shown.
export function useStartAuthorization({
  workspaceId,
  form,
}: {
  workspaceId: string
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
  const leave = (draft: OAuthDraft | undefined) => ({
    onSuccess: (
      { authorizationUrl }: { authorizationUrl: string },
      { data }: { data: SiteStartConnectionOAuthInput },
    ) => {
      if (draft) {
        rememberOAuthDraft(workspaceId, authorizationUrl, { providerId: data.providerId, draft })
      }
      window.location.assign(authorizationUrl)
    },
  })
  return {
    isPending: attempt.isPending,
    isSuccess: attempt.isSuccess,
    start: (data: SiteStartConnectionOAuthInput) =>
      attempt.mutate({ workspaceId, data }, leave(undefined)),
    startAndWait: async (data: SiteStartConnectionOAuthInput, draft?: OAuthDraft) => {
      await attempt.mutateAsync({ workspaceId, data }, leave(draft))
    },
  }
}
