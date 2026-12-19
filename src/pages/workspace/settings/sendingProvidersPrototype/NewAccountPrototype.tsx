// PROTOTYPE (throwaway): /settings/sending-providers/$providerId/accounts/new. The heading says what
// is added and to which Provider; the form is today's account-and-first-sender form (ADR 0299),
// opened straight on a new account. It saves for real (the worktree's own database) and then goes
// where today's form goes.
import { Alert, Stack } from '@mantine/core'
import { useSuspenseQuery } from '@tanstack/react-query'

import { NotFoundPage } from '../../../../components/NotFoundPage.tsx'
import { QueryBoundary } from '../../../../components/QueryBoundary.tsx'
import { useResourceKind } from '../../../../components/resourceKind.tsx'
import {
  ProviderAbout,
  SendingProviderLogo,
} from '../../../../components/sending-setup/ProviderHeader.tsx'
import { sendingProviderTile } from '../../../../components/sending-setup/providerSetup.ts'
import { TableSkeleton } from '../../../../components/Skeletons.tsx'
import { siteConnectionsCatalogOptions } from '../../../../generated/site/@tanstack/react-query.gen.ts'
import { Route } from '../../../../routes/workspaces/$workspaceId/settings/sending-providers_/$providerId_/accounts/new.tsx'
import { can } from '../../../../utils/permissions.ts'
import { ProviderSetup } from '../connect-sending-provider.tsx'
import { SettingsFrame } from '../SettingsFrame.tsx'
import { PrototypeVariantSwitcher } from './switcher.tsx'

export function NewAccountPrototype() {
  return (
    <QueryBoundary fallback={<TableSkeleton />} errorTitle="Could not load">
      <NewAccount />
      <PrototypeVariantSwitcher />
    </QueryBoundary>
  )
}

function NewAccount() {
  const kind = useResourceKind('sendingProvider')
  const { workspaceId, providerId } = Route.useParams()
  const { data: catalog } = useSuspenseQuery(
    siteConnectionsCatalogOptions({ path: { workspaceId } }),
  )
  const provider = catalog.find((entry) => entry.providerId === providerId)
  if (!provider) {
    return <NotFoundPage />
  }
  const tile = sendingProviderTile(provider)
  const bot = tile === 'connectedTelegram'
  return (
    <Stack>
      <SettingsFrame
        workspaceId={workspaceId}
        kind={kind}
        title={bot ? 'Add a Telegram bot' : `Add a ${provider.displayName} account`}
        logo={<SendingProviderLogo provider={provider} workspaceId={workspaceId} />}
      >
        {(workspace) => (
          <Stack>
            <ProviderAbout workspaceId={workspaceId} provider={provider} />
            {tile && can(workspace, 'integrations:manage') ? (
              <ProviderSetup
                workspaceId={workspaceId}
                provider={provider}
                tile={tile}
                startNew
              />
            ) : (
              <Alert>This Provider cannot be set up here.</Alert>
            )}
          </Stack>
        )}
      </SettingsFrame>
    </Stack>
  )
}
