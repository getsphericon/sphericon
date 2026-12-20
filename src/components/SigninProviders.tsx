import { Button, Divider, Stack } from '@mantine/core'
import { IconBrandGithub, IconBrandGoogle } from '@tabler/icons-react'
import type { Icon } from '@tabler/icons-react'
import { useQuery } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'

import { client } from '../generated/site/client.gen.ts'
import type { SiteAuthSignInProviderAuthorizationGetData } from '../generated/site/types.gen.ts'
import { signinProvidersOptions } from '../hooks/signinProvidersOptions.ts'

const providerIcons: Record<string, Icon> = {
  github: IconBrandGithub,
  google: IconBrandGoogle,
}

// The URL that starts a sign-in with a provider: the browser navigates to it (the server
// redirects to the provider), so it is built from the contract, not fetched.
function signinStartUrl(
  provider: string,
  returnTo: string | undefined,
  link: { invitation?: string | undefined; join?: string | undefined },
) {
  const { invitation, join } = link
  return client.buildUrl<SiteAuthSignInProviderAuthorizationGetData>({
    url: '/sign-in-providers/{provider}/authorization',
    path: { provider },
    query: {
      ...(returnTo ? { return_to: returnTo } : {}),
      ...(invitation ? { invitation } : {}),
      ...(join ? { join } : {}),
    },
  })
}

// The "Continue with <provider>" buttons of the login and sign-up pages (ADR 0048): one per
// Sign-in provider the Instance enabled, and nothing at all when it enabled none, so the
// pages stay as they were. `returnTo` is the in-app path to land on afterwards; `invitation`
// is the token of an Invitation link, which the sign-in then accepts; `join` is the token of a
// Join link, which the sign-in then joins the Workspace by; `separator` puts the "or"
// rule below the buttons (before a form that follows them), above them (after a form that
// precedes them) or nowhere.
export function SigninProviders({
  returnTo,
  invitation,
  join,
  separator = 'below',
}: {
  returnTo?: string | undefined
  invitation?: string | undefined
  join?: string | undefined
  separator?: 'above' | 'below' | false
}) {
  const { t } = useTranslation()
  const { data } = useQuery(signinProvidersOptions())

  if (!data || data.items.length === 0) {
    return null
  }

  return (
    <Stack>
      {separator === 'above' ? (
        <Divider label={t(($) => $.signin.or)} labelPosition="center" />
      ) : null}
      {data.items.map((provider) => {
        const ProviderIcon = providerIcons[provider.name]
        return (
          <Button
            key={provider.name}
            leftSection={ProviderIcon ? <ProviderIcon size={18} /> : undefined}
            component="a"
            href={signinStartUrl(provider.name, returnTo, { invitation, join })}
            variant="default"
          >
            {t(($) => $.signin.continueWith, { provider: provider.displayName })}
          </Button>
        )
      })}
      {separator === 'below' ? (
        <Divider label={t(($) => $.signin.or)} labelPosition="center" />
      ) : null}
    </Stack>
  )
}
