import { Alert, Button, Container, Stack } from '@mantine/core'
import { useQuery } from '@tanstack/react-query'
import { useRouter } from '@tanstack/react-router'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'

import { PageHeader } from '../../components/PageHeader.tsx'
import { ButtonLink } from '../../components/RouterLink.tsx'
import {
  getSiteConnectionsCatalogQueryOptions,
  useSiteConnectionsCreateOAuthAttemptCompletion,
} from '../../generated/site-orval/site-connections/site-connections.ts'
import { useMutationFeedback } from '../../hooks/useMutationFeedback.ts'
import { Route as dataSourcesRoute } from '../../routes/workspaces/$workspaceId/settings/data-sources/index.tsx'
import { catalogEntry } from '../../utils/catalogEntry.ts'
import { dataSourceKind, dataSourceLink } from '../../utils/dataSourceLink.ts'
import { clearStoreOAuth, readStoreOAuth } from '../../utils/storeOAuth.ts'

export function ProviderOAuthPage() {
  const actionFeedback = useMutationFeedback()

  const { t } = useTranslation()
  const { history } = useRouter()
  // Pass the exact Provider query for signature verification. Router search values are re-encoded.
  const [callbackQuery] = useState(() => history.location.search.slice(1))
  const query = new URLSearchParams(callbackQuery)
  const state = query.get('state')
  // The prefix routes the callback. The Site API verifies the complete state within that Workspace.
  const workspaceId = state?.match(/^([1-9][0-9]*)\./)?.[1]
  const attempt = workspaceId ? readStoreOAuth(workspaceId) : undefined
  const pending = attempt?.state === state ? attempt : undefined
  const finish = useSiteConnectionsCreateOAuthAttemptCompletion({
    mutation: {
      onSuccess: (_result, request) => {
        if (pending) {
          clearStoreOAuth(request.workspaceId)
        }
      },
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.settings.connectionOAuth.error),
        ),
    },
  })
  const providerId = finish.data?.providerId ?? pending?.providerId
  const catalog = useQuery({
    ...getSiteConnectionsCatalogQueryOptions(workspaceId ?? ''),
    enabled: workspaceId !== undefined && providerId !== undefined,
  })
  const provider = catalogEntry(catalog.data, providerId)
  const interrupted = query.has('error') || finish.isError

  function returnLink(id: string) {
    const params = { workspaceId: id }
    if (providerId && !catalog.isPending) {
      const kind = provider ? dataSourceKind(provider) : undefined
      return (
        <ButtonLink {...dataSourceLink(id, providerId, kind ?? 'store')} variant="default">
          {finish.data ? t(($) => $.settings.store.open) : t(($) => $.settings.store.continue)}
        </ButtonLink>
      )
    }
    return (
      <ButtonLink to={dataSourcesRoute.to} params={params} variant="default">
        {t(($) => $.settings.store.return)}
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
            {finish.data && <Alert>{t(($) => $.settings.store.saved)}</Alert>}
            {interrupted && <Alert color="red">{t(($) => $.settings.store.interrupted)}</Alert>}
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
