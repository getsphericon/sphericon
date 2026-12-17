import { Alert, Button, Container, Stack } from '@mantine/core'
import { useQuery } from '@tanstack/react-query'
import { useRouter } from '@tanstack/react-router'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'

import { PageHeader } from '../../components/PageHeader.tsx'
import { ButtonLink } from '../../components/RouterLink.tsx'
import {
  siteConnectionsCatalogOptions,
  siteConnectionsCompleteOAuthMutation,
} from '../../generated/site/@tanstack/react-query.gen.ts'
import { useResourceMutation } from '../../hooks/useResourceMutation.ts'
import { Route as connectStoreRoute } from '../../routes/workspaces/$workspaceId/settings/data-sources/connect-store/$providerId.tsx'
import { Route as dataSourcesRoute } from '../../routes/workspaces/$workspaceId/settings/data-sources/index.tsx'
import { Route as storeRoute } from '../../routes/workspaces/$workspaceId/settings/data-sources/stores/$connectionId.tsx'
import { clearStoreOAuth, readStoreOAuth } from '../../utils/storeOAuth.ts'
import { isStoreProvider } from '../../utils/storeProvider.ts'

export function ProviderOAuthPage() {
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
  const finish = useResourceMutation({
    mutation: siteConnectionsCompleteOAuthMutation(),
    errorTitle: t(($) => $.settings.connectionOAuth.error),
    onDone: (_result, request) => {
      if (pending) {
        clearStoreOAuth(request.path.workspaceId)
      }
    },
  })
  const { data: catalog } = useQuery({
    ...siteConnectionsCatalogOptions({ path: { workspaceId: workspaceId ?? '' } }),
    enabled: workspaceId !== undefined && finish.data !== undefined,
  })
  const finishedProvider = catalog?.find(({ providerId }) => providerId === finish.data?.providerId)
  const connectionId =
    finishedProvider && isStoreProvider(finishedProvider) ? finish.data?.id : pending?.connectionId
  const interrupted = query.has('error') || finish.isError

  function returnLink(id: string) {
    const params = { workspaceId: id }
    if (connectionId) {
      return (
        <ButtonLink to={storeRoute.to} params={{ ...params, connectionId }} variant="default">
          {t(($) => $.settings.store.open)}
        </ButtonLink>
      )
    }
    if (pending) {
      return (
        <ButtonLink
          to={connectStoreRoute.to}
          params={{ ...params, providerId: pending.providerId }}
          variant="default"
        >
          {t(($) => $.settings.store.continue)}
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
                onClick={() => finish.mutate({ path: { workspaceId }, body: { callbackQuery } })}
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
