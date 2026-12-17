import { Alert, Button, Container, Stack, Title } from '@mantine/core'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'

import { ButtonLink } from '../../components/RouterLink.tsx'
import { siteConnectionsCompleteOAuthMutation } from '../../generated/site/@tanstack/react-query.gen.ts'
import { useResourceMutation } from '../../hooks/useResourceMutation.ts'
import { Route as connectionsRoute } from '../../routes/workspaces/$workspaceId/settings/connections.tsx'

export function ProviderOAuthPage() {
  const { t } = useTranslation()
  const [callbackQuery] = useState(() => window.location.search.slice(1))
  const [saved, setSaved] = useState(false)
  const state = new URLSearchParams(callbackQuery).get('state')
  // The prefix routes the callback. The Site API verifies the complete state within that Workspace.
  const workspaceId = state?.match(/^([1-9][0-9]*)\./)?.[1]
  const finish = useResourceMutation({
    mutation: siteConnectionsCompleteOAuthMutation(),
    errorTitle: t(($) => $.settings.connectionOAuth.error),
    onDone: () => setSaved(true),
  })
  return (
    <Container size="xs" py="xl">
      <Stack>
        <Title order={1}>{t(($) => $.settings.connectionOAuth.title)}</Title>
        {!workspaceId && <Alert color="red">{t(($) => $.settings.connectionOAuth.error)}</Alert>}
        {workspaceId && (
          <>
            {saved ? (
              <Alert>{t(($) => $.settings.connectionOAuth.saved)}</Alert>
            ) : (
              <Button
                loading={finish.isPending}
                onClick={() => finish.mutate({ path: { workspaceId }, body: { callbackQuery } })}
              >
                {t(($) => $.settings.connectionOAuth.finish)}
              </Button>
            )}
            <ButtonLink to={connectionsRoute.to} params={{ workspaceId }} variant="default">
              {t(($) => $.settings.connectionOAuth.return)}
            </ButtonLink>
          </>
        )}
      </Stack>
    </Container>
  )
}
