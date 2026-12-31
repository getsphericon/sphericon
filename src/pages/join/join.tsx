import { Alert, Button, Divider, Loader, Stack, Text } from '@mantine/core'
import { usePrefetchQuery, useQuery, useSuspenseQuery } from '@tanstack/react-query'
import { useLocation, useNavigate } from '@tanstack/react-router'
import { useTranslation } from 'react-i18next'

import { CenteredLayout } from '../../components/CenteredLayout.tsx'
import { PageHeader } from '../../components/PageHeader.tsx'
import { QueryBoundary } from '../../components/QueryBoundary.tsx'
import { ButtonLink } from '../../components/RouterLink.tsx'
import { SigninProviders } from '../../components/SigninProviders.tsx'
import { SignUpForm } from '../../components/SignUpForm.tsx'
import {
  getSitePublicJoinLinksLookupSuspenseQueryOptions,
  useSitePublicJoinLinksAccept,
} from '../../generated/site-orval/site-join-link/site-join-link.ts'
import { getSiteWorkspacesListSuspenseQueryOptions } from '../../generated/site-orval/site-workspaces/site-workspaces.ts'
import { useMutationFeedback } from '../../hooks/useMutationFeedback.ts'
import { useStillHere } from '../../hooks/useStillHere.ts'
import { requiresEmailVerification } from '../../instance.ts'
import { Route as joinRoute } from '../../routes/join/$token.tsx'
import { Route as loginRoute } from '../../routes/sign-in.tsx'
import { Route as overviewRoute } from '../../routes/workspaces/$workspaceId/index.tsx'

// JoinLoading shows while the link is looked up and the session probed.
function JoinLoading() {
  const { t } = useTranslation()
  return (
    <CenteredLayout maw={420} align="center">
      <Loader />
      <Text c="dimmed">{t(($) => $.joinWorkspace.loading)}</Text>
    </CenteredLayout>
  )
}

// The reads of the page. The link is looked up with `retry: false`, as is the session probe (a
// refused probe means signed out).
const lookupOptions = (token: string) => ({
  ...getSitePublicJoinLinksLookupSuspenseQueryOptions(token),
  retry: false,
})
const sessionOptions = () => ({ ...getSiteWorkspacesListSuspenseQueryOptions(), retry: false })

export function JoinWorkspacePage() {
  const { t } = useTranslation()
  const { token } = joinRoute.useParams()
  usePrefetchQuery(lookupOptions(token))
  usePrefetchQuery(sessionOptions())

  return (
    <QueryBoundary
      fallback={<JoinLoading />}
      errorTitle={t(($) => $.joinWorkspace.errorTitle)}
      // A link that cannot be looked up is unknown, revoked, replaced or ended, all alike.
      renderError={() => (
        <CenteredLayout maw={420}>
          <Alert color="red" title={t(($) => $.joinWorkspace.errorTitle)}>
            {t(($) => $.joinWorkspace.invalid)}
          </Alert>
        </CenteredLayout>
      )}
    >
      <JoinWorkspace />
    </QueryBoundary>
  )
}

function JoinWorkspace() {
  const actionFeedback = useMutationFeedback()

  const { t } = useTranslation()
  const navigate = useNavigate()
  const stillHere = useStillHere()
  const { token } = joinRoute.useParams()
  const location = useLocation()
  // Set when the server's provider callback sent the person back here without joining.
  const { error: signinError } = joinRoute.useSearch()
  const link = useSuspenseQuery(lookupOptions(token)).data
  // A signed-in person joins at once; anyone else signs up here or signs in first. A refused probe
  // means signed out, not a failure, so it stays out of the boundary.
  const session = useQuery(sessionOptions())
  const verificationRequired = requiresEmailVerification()

  const join = useSitePublicJoinLinksAccept({
    mutation: {
      onSuccess: async ({ workspaceId }) => {
        if (stillHere()) {
          await navigate({ to: overviewRoute.to, params: { workspaceId } })
        }
      },
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.joinWorkspace.errorTitle),
        ),
    },
  })

  if (session.isLoading) {
    return <JoinLoading />
  }

  return (
    <CenteredLayout maw={420}>
      <PageHeader title={t(($) => $.joinWorkspace.title)} />
      <Text>{t(($) => $.joinWorkspace.intro, { workspace: link.workspaceName })}</Text>

      {signinError ? (
        <Alert color="red" title={t(($) => $.signin.errorTitle)}>
          {t(($) => $.signin.errors[signinError])}
        </Alert>
      ) : null}

      {session.isSuccess ? (
        <Button loading={join.isPending} onClick={() => join.mutate({ token })}>
          {t(($) => $.joinWorkspace.joinButton, { workspace: link.workspaceName })}
        </Button>
      ) : (
        <Stack>
          <SigninProviders join={token} />
          <SignUpForm
            email=""
            verificationRequired={verificationRequired}
            joinLink={token}
            onSignedUp={async () => {
              if (stillHere()) {
                await navigate({ to: loginRoute.to })
              }
            }}
          />
          <Divider label={t(($) => $.joinWorkspace.haveAccount)} labelPosition="center" />
          <ButtonLink variant="default" to={loginRoute.to} search={{ redirect: location.href }}>
            {t(($) => $.joinWorkspace.signInButton)}
          </ButtonLink>
        </Stack>
      )}
    </CenteredLayout>
  )
}
