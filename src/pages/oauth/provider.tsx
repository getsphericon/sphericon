import { Alert, Button, Container, Stack } from '@mantine/core'
import { useRouter } from '@tanstack/react-router'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'

import { PageHeader } from '../../components/PageHeader.tsx'
import { ButtonLink } from '../../components/RouterLink.tsx'
import { useSiteConnectionsCreateOAuthAttemptCompletion } from '../../generated/site-orval/site-connections/site-connections.ts'
import { useMutationFeedback } from '../../hooks/useMutationFeedback.ts'
import { useProviderEntry } from '../../hooks/useProviderEntry.ts'
import { Route as adPlatformsRoute } from '../../routes/workspaces/$workspaceId/settings/ad-platforms.tsx'
import { Route as dataSourcesRoute } from '../../routes/workspaces/$workspaceId/settings/data-sources.tsx'
import { Route as connectionRoute } from '../../routes/workspaces/$workspaceId/settings/data-sources_/platforms/$platform/connections/$connectionId.tsx'
import { dataSourceLink } from '../../utils/dataSourceLink.ts'
import { clearStoreOAuth, readStoreOAuth } from '../../utils/storeOAuth.ts'
import type { AccountPage } from '../../utils/storeOAuth.ts'

// Whether the return leads to Ad platforms rather than to the Data source's page. A tab that could
// not keep where it left from asks the catalog what the account is for.
function useReturnsToAdPlatforms(
  workspaceId: string | undefined,
  {
    page,
    providerId,
    unkept,
  }: { page: AccountPage | undefined; providerId: string | undefined; unkept: boolean },
) {
  const entry = useProviderEntry(workspaceId ?? '', providerId ?? '', unkept)
  return page === 'adPlatforms' || Boolean(entry?.adAudiences && !entry.dataSource)
}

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
  // Read once: saving the authorization clears what the tab keeps, and the return still leads
  // where the attempt left from.
  const [pending] = useState(() => {
    const attempt = workspaceId ? readStoreOAuth(workspaceId) : undefined
    return attempt?.state === state ? attempt : undefined
  })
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
  const adPlatform = useReturnsToAdPlatforms(workspaceId, {
    page: pending?.page,
    providerId,
    unkept: !pending && finish.data !== undefined,
  })
  const interrupted = query.has('error') || finish.isError

  function returnLink(id: string) {
    const params = { workspaceId: id }
    if (adPlatform) {
      return (
        <ButtonLink to={adPlatformsRoute.to} params={params} variant="default">
          {t(($) => $.settings.adPlatforms.return)}
        </ButtonLink>
      )
    }
    // A saved authorization is of a Connection, which has an address over its Data source's page.
    if (finish.data) {
      return (
        <ButtonLink
          to={connectionRoute.to}
          params={{
            workspaceId: id,
            platform: finish.data.providerId,
            connectionId: finish.data.id,
          }}
          variant="default"
        >
          {t(($) => $.settings.store.open)}
        </ButtonLink>
      )
    }
    if (providerId) {
      return (
        <ButtonLink {...dataSourceLink(id, providerId)} variant="default">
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
