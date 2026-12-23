import { Alert, Stack } from '@mantine/core'
import { useSuspenseQueries } from '@tanstack/react-query'
import { useNavigate } from '@tanstack/react-router'
import { useTranslation } from 'react-i18next'

import { NotFoundPage } from '../../../components/NotFoundPage.tsx'
import { QueryBoundary } from '../../../components/QueryBoundary.tsx'
import { AnchorLink } from '../../../components/RouterLink.tsx'
import { NewAccountForm } from '../../../components/sending-setup/NewAccountForm.tsx'
import {
  ProviderAbout,
  SendingProviderLogo,
} from '../../../components/sending-setup/ProviderHeader.tsx'
import { genericSenderChannels } from '../../../components/sending-setup/providerSetup.ts'
import { useUnsupportedMessage } from '../../../components/sending-setup/UnsupportedMessage.tsx'
import { BlockSkeleton } from '../../../components/Skeletons.tsx'
import {
  getSiteConnectionsCatalogSuspenseQueryOptions,
  getSiteConnectionsListSuspenseQueryOptions,
} from '../../../generated/site-orval/site-connections/site-connections.ts'
import { Route as sendingProvidersRoute } from '../../../routes/workspaces/$workspaceId/settings/sending-providers.tsx'
import { Route as providerRoute } from '../../../routes/workspaces/$workspaceId/settings/sending-providers_/$providerId.tsx'
import { Route as accountRoute } from '../../../routes/workspaces/$workspaceId/settings/sending-providers_/$providerId_/accounts/$accountId.tsx'
import { Route } from '../../../routes/workspaces/$workspaceId/settings/sending-providers_/$providerId_/accounts/new.tsx'
import { catalogEntry } from '../../../utils/catalogEntry.ts'
import { can } from '../../../utils/permissions.ts'
import { SettingsFrame } from './SettingsFrame.tsx'

// Add account (ADR 0319): the access, then the first sender, saved together; it lands on the
// account's page.
export function NewSendingAccountPage() {
  const { t } = useTranslation()
  return (
    <QueryBoundary
      fallback={<BlockSkeleton />}
      errorTitle={t(($) => $.settings.providerCatalog.loadError)}
    >
      <NewSendingAccount />
    </QueryBoundary>
  )
}

function NewSendingAccount() {
  const { workspaceId, providerId } = Route.useParams()
  const { t } = useTranslation()
  const navigate = useNavigate()
  const unsupportedMessage = useUnsupportedMessage()

  const [{ data: catalog }, { data: connections }] = useSuspenseQueries({
    queries: [
      getSiteConnectionsCatalogSuspenseQueryOptions(workspaceId),
      getSiteConnectionsListSuspenseQueryOptions(workspaceId),
    ],
  })
  const provider = catalogEntry(catalog, providerId)
  if (!provider || provider.builtIn) {
    return <NotFoundPage />
  }
  const canSend = genericSenderChannels(provider).length > 0
  return (
    <SettingsFrame
      workspaceId={workspaceId}
      title={t(($) => $.settings.sendingProviders.addNoun, { noun: provider.accountNoun })}
      trail={[
        <AnchorLink key="list" to={sendingProvidersRoute.to} params={{ workspaceId }}>
          {t(($) => $.settings.sendingProviders.title)}
        </AnchorLink>,
        <AnchorLink key="provider" to={providerRoute.to} params={{ workspaceId, providerId }}>
          {provider.displayName}
        </AnchorLink>,
      ]}
      logo={<SendingProviderLogo provider={provider} workspaceId={workspaceId} />}
    >
      {(workspace) => {
        let setup
        if (provider.setup === 'upgradeRequired') {
          setup = <Alert>{t(($) => $.settings.providerCatalog.upgradeRequired)}</Alert>
        } else if (provider.setupKind !== 'accountSchema' || !canSend) {
          setup = (
            <Alert>
              {provider.setup === 'unsupportedProvider'
                ? unsupportedMessage(provider.unsupported, 'long')
                : t(($) => $.settings.providerCatalog.setupUnavailable)}
            </Alert>
          )
        } else if (!can(workspace, 'integrations:manage')) {
          setup = <Alert>{t(($) => $.settings.sendingProviders.connect.forbidden)}</Alert>
        } else {
          setup = (
            <NewAccountForm
              key={providerId}
              workspaceId={workspaceId}
              provider={provider}
              accountNames={connections.map(({ name }) => name)}
              onSaved={(connectionId) =>
                void navigate({
                  to: accountRoute.to,
                  params: { workspaceId, providerId, accountId: connectionId },
                })
              }
            />
          )
        }
        return (
          <Stack>
            <ProviderAbout provider={provider} />
            {setup}
          </Stack>
        )
      }}
    </SettingsFrame>
  )
}
