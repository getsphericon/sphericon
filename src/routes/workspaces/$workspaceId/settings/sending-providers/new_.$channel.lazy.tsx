import { createLazyFileRoute } from '@tanstack/react-router'

import { ChannelProviderCatalogModal } from '../../../../../components/sending-setup/ProviderCatalogModal.tsx'

export const Route = createLazyFileRoute(
  '/workspaces/$workspaceId/settings/sending-providers/new_/$channel',
)({
  component: ChannelProviderCatalogModal,
})
