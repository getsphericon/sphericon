// PROTOTYPE (throwaway): /settings/sending-providers/$providerId/accounts/$accountId/senders/new, a
// modal over the account's page with today's sender form. Closing or saving goes back to the
// account. It saves for real (the worktree's own database).
import { Alert, Modal } from '@mantine/core'
import { useSuspenseQueries } from '@tanstack/react-query'

import { QueryBoundary } from '../../../../components/QueryBoundary.tsx'
import { CreateIntegrationForm } from '../../../../components/sending-setup/CreateIntegrationForm.tsx'
import { sendingProviderTile } from '../../../../components/sending-setup/providerSetup.ts'
import { BlockSkeleton } from '../../../../components/Skeletons.tsx'
import {
  siteConnectionsCatalogOptions,
  siteConnectionsGetOptions,
  siteIntegrationsListOptions,
} from '../../../../generated/site/@tanstack/react-query.gen.ts'
import { Route as accountRoute } from '../../../../routes/workspaces/$workspaceId/settings/sending-providers_/$providerId_/accounts/$accountId.tsx'
import { Route } from '../../../../routes/workspaces/$workspaceId/settings/sending-providers_/$providerId_/accounts/$accountId/senders/new.tsx'
import { accountSenders, hasDefaultSender } from '../accountSenders.ts'

export function NewSenderModalPrototype() {
  const { workspaceId, providerId, accountId } = Route.useParams()
  const { variant } = Route.useSearch()
  const navigate = Route.useNavigate()
  const close = () =>
    void navigate({
      to: accountRoute.to,
      params: { workspaceId, providerId, accountId },
      search: { variant },
    })
  return (
    <Modal opened onClose={close} size="lg" title="Add sender">
      <QueryBoundary fallback={<BlockSkeleton />} errorTitle="Could not load">
        <NewSender workspaceId={workspaceId} accountId={accountId} onClose={close} />
      </QueryBoundary>
    </Modal>
  )
}

function NewSender({
  workspaceId,
  accountId,
  onClose,
}: {
  workspaceId: string
  accountId: string
  onClose: () => void
}) {
  const path = { workspaceId }
  const [{ data: connection }, { data: catalog }, { data: senders }] = useSuspenseQueries({
    queries: [
      siteConnectionsGetOptions({ path: { ...path, id: accountId } }),
      siteConnectionsCatalogOptions({ path }),
      siteIntegrationsListOptions({ path }),
    ],
  })
  const provider = catalog.find(({ providerId }) => providerId === connection.providerId)
  const tile = provider && sendingProviderTile(provider)
  if (
    !provider ||
    !tile ||
    connection.paused ||
    (tile === 'connectedTelegram' && accountSenders(senders, accountId).length > 0)
  ) {
    return <Alert>This account cannot take another sender.</Alert>
  }
  return (
    <CreateIntegrationForm
      workspaceId={workspaceId}
      connection={connection}
      tile={tile}
      provider={provider.displayName}
      smsSendSchema={provider.smsSendSchema}
      hasActive={hasDefaultSender(senders, tile)}
      onBack={onClose}
      onDone={onClose}
      submission={{ start: () => crypto.randomUUID(), clear: () => {}, recover: () => {} }}
    />
  )
}
