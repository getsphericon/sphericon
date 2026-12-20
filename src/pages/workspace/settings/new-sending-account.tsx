import { Alert, Stack } from '@mantine/core'
import { useSuspenseQueries } from '@tanstack/react-query'
import { useNavigate } from '@tanstack/react-router'
import { useTranslation } from 'react-i18next'

import { NotFoundPage } from '../../../components/NotFoundPage.tsx'
import { QueryBoundary } from '../../../components/QueryBoundary.tsx'
import { useResourceKind } from '../../../components/resourceKind.tsx'
import { NewAccountForm } from '../../../components/sending-setup/NewAccountForm.tsx'
import {
  ProviderAbout,
  SendingProviderLogo,
} from '../../../components/sending-setup/ProviderHeader.tsx'
import {
  genericSenderChannels,
  sendingProviderTile,
} from '../../../components/sending-setup/providerSetup.ts'
import { useUnsupportedMessage } from '../../../components/sending-setup/UnsupportedMessage.tsx'
import { BlockSkeleton } from '../../../components/Skeletons.tsx'
import {
  siteConnectionsCatalogOptions,
  siteConnectionsListOptions,
  siteIntegrationsListOptions,
} from '../../../generated/site/@tanstack/react-query.gen.ts'
import { Route as accountRoute } from '../../../routes/workspaces/$workspaceId/settings/sending-providers_/$providerId_/accounts/$accountId.tsx'
import { Route } from '../../../routes/workspaces/$workspaceId/settings/sending-providers_/$providerId_/accounts/new.tsx'
import { can } from '../../../utils/permissions.ts'
import { hasDefaultSender } from './accountSenders.ts'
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
  const kind = useResourceKind('sendingProvider')
  const path = { workspaceId }
  const [{ data: catalog }, { data: connections }, { data: senders }] = useSuspenseQueries({
    queries: [
      siteConnectionsCatalogOptions({ path }),
      siteConnectionsListOptions({ path }),
      siteIntegrationsListOptions({ path }),
    ],
  })
  const provider = catalog.find((entry) => entry.providerId === providerId)
  if (!provider || provider.builtIn) {
    return <NotFoundPage />
  }
  const tile = sendingProviderTile(provider)
  const canSend = tile !== undefined || genericSenderChannels(provider).length > 0
  return (
    <SettingsFrame
      workspaceId={workspaceId}
      title={t(($) => $.settings.sendingProviders.newAccount.title)}
      kind={kind}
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
              tile={tile}
              accountNames={connections.map(({ name }) => name)}
              hasActive={tile !== undefined && hasDefaultSender(senders, tile)}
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
            <ProviderAbout workspaceId={workspaceId} provider={provider} />
            {setup}
          </Stack>
        )
      }}
    </SettingsFrame>
  )
}
