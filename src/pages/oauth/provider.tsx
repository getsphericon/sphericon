import { Alert, Button, Container, Stack } from '@mantine/core'
import { useRouter } from '@tanstack/react-router'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'

import { PageHeader } from '../../components/PageHeader.tsx'
import { ButtonLink } from '../../components/RouterLink.tsx'
import { useSiteConnectionsCreateOAuthAttemptCompletion } from '../../generated/site-orval/site-connections/site-connections.ts'
import { useMutationFeedback } from '../../hooks/useMutationFeedback.ts'
import { Route as integrationsRoute } from '../../routes/workspaces/$workspaceId/settings/integrations.tsx'
import { dataSourceLink, integrationConnectionLink } from '../../utils/dataSourceLink.ts'
import { clearOAuthDraft, readOAuthDraft } from '../../utils/oauthDraft.ts'
import { oauthOrigin } from '../../utils/oauthOrigin.ts'

export function ProviderOAuthPage() {
  const actionFeedback = useMutationFeedback()

  const { t } = useTranslation()
  const { history } = useRouter()
  // Pass the exact Provider query for signature verification. Router search values are re-encoded.
  const [callbackQuery] = useState(() => history.location.search.slice(1))
  const query = new URLSearchParams(callbackQuery)
  const state = query.get('state')
  const origin = oauthOrigin(state)
  const workspaceId = origin?.workspaceId
  const finish = useSiteConnectionsCreateOAuthAttemptCompletion({
    mutation: {
      onSuccess: (_result, request) => {
        if (readOAuthDraft(request.workspaceId)?.state === state) {
          clearOAuthDraft(request.workspaceId)
        }
      },
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.settings.connectionOAuth.error),
        ),
    },
  })
  const interrupted = query.has('error') || finish.isError

  // Back to the page the authorization was started from: the Connection, or for a new one its
  // service until it is saved.
  function returnLink(id: string) {
    const providerId = finish.data?.providerId ?? origin?.providerId
    const connectionId = finish.data?.id ?? origin?.connectionId
    if (!providerId) {
      return (
        <ButtonLink to={integrationsRoute.to} params={{ workspaceId: id }} variant="default">
          {t(($) => $.settings.store.return)}
        </ButtonLink>
      )
    }
    return connectionId ? (
      <ButtonLink {...integrationConnectionLink(id, providerId, connectionId)} variant="default">
        {t(($) => $.settings.store.open)}
      </ButtonLink>
    ) : (
      <ButtonLink {...dataSourceLink(id, providerId)} variant="default">
        {t(($) => $.settings.store.continue)}
      </ButtonLink>
    )
  }

  return (
    <Container size="xs" py="xl">
      <Stack>
        <PageHeader title={t(($) => $.settings.connectionOAuth.title)} />
        {!workspaceId && <Alert color="red">{t(($) => $.settings.connectionOAuth.error)}</Alert>}
        {workspaceId && (
          <>
            {finish.data && <Alert>{t(($) => $.settings.connectionOAuth.saved)}</Alert>}
            {interrupted && (
              <Alert color="red">{t(($) => $.settings.connectionOAuth.notSaved)}</Alert>
            )}
            {!finish.data && !interrupted && (
              <Button
                loading={finish.isPending}
                onClick={() => finish.mutate({ workspaceId, data: { callbackQuery } })}
              >
                {t(($) => $.settings.connectionOAuth.finish)}
              </Button>
            )}
            {returnLink(workspaceId)}
          </>
        )}
      </Stack>
    </Container>
  )
}
