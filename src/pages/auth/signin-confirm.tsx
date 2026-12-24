import { Loader, Text } from '@mantine/core'
import { useSuspenseQuery } from '@tanstack/react-query'
import { Navigate } from '@tanstack/react-router'
import type { RegisteredRouter } from '@tanstack/react-router'
import { useTranslation } from 'react-i18next'

import { PageHeader } from '../../components/PageHeader.tsx'
import { QueryBoundary } from '../../components/QueryBoundary.tsx'
import { AnchorLink } from '../../components/RouterLink.tsx'
import { StatusCard } from '../../components/StatusCard.tsx'
import {
  getSiteAuthSignInConfirmationsCreateMutationKey,
  siteAuthSignInConfirmationsCreate,
} from '../../generated/site-orval/site-auth/site-auth.ts'
import { Route as loginRoute } from '../../routes/sign-in.tsx'
import { Route as signinConfirmRoute } from '../../routes/sign-in_/confirm.tsx'
import { hasErrorStatus } from '../../utils/apiErrors.ts'
import { oneShotTokenQuery } from '../../utils/oneShotToken.ts'

function Message({ title, body }: { title: string; body: string }) {
  const { t } = useTranslation()
  return (
    <>
      <PageHeader title={title} />
      <Text variant="description" ta="center">
        {body}
      </Text>
      <AnchorLink to={loginRoute.to} size="sm" mt="md">
        {t(($) => $.signinConfirm.goToLogin)}
      </AnchorLink>
    </>
  )
}

// Opening the link finishes the sign-in. The server does it only for the browser the sign-in began
// in, so a mail scanner that opens the page consumes nothing.
function Follow({ token }: { token: string }) {
  const { t } = useTranslation()
  const { data } = useSuspenseQuery(
    oneShotTokenQuery(
      [...getSiteAuthSignInConfirmationsCreateMutationKey(), token],
      async () => {
        try {
          const { location } = await siteAuthSignInConfirmationsCreate({ token })
          return { location }
        } catch (error) {
          // Another browser (409) is an answer, not a fault, as a spent link (400) is.
          if (hasErrorStatus(error, [409])) {
            return 'elsewhere' as const
          }
          throw error
        }
      },
      'invalid' as const,
    ),
  )

  if (data === 'elsewhere') {
    return (
      <Message
        title={t(($) => $.signinConfirm.elsewhereTitle)}
        body={t(($) => $.signinConfirm.elsewhereBody)}
      />
    )
  }
  if (data === 'invalid') {
    return (
      <Message
        title={t(($) => $.signinConfirm.errorTitle)}
        body={t(($) => $.signinConfirm.errorBody)}
      />
    )
  }
  // A full load, as after a provider's own redirect: the session cookie is new. The type arguments
  // are those of `navigate`, which takes an `href` with no `to`.
  return <Navigate<RegisteredRouter, string, '.'> href={data.location} reloadDocument />
}

export function SigninConfirmPage() {
  const { t } = useTranslation()
  const { token } = signinConfirmRoute.useSearch()

  if (!token) {
    return (
      <StatusCard>
        <Message
          title={t(($) => $.signinConfirm.checkEmailTitle)}
          body={t(($) => $.signinConfirm.checkEmailBody)}
        />
      </StatusCard>
    )
  }

  return (
    <StatusCard>
      <QueryBoundary
        fallback={
          <>
            <Loader />
            <Text c="dimmed">{t(($) => $.signinConfirm.working)}</Text>
          </>
        }
        errorTitle={t(($) => $.signinConfirm.errorTitle)}
      >
        <Follow token={token} />
      </QueryBoundary>
    </StatusCard>
  )
}
