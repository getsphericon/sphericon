import { createLazyFileRoute } from '@tanstack/react-router'

import { ProviderCatalogModal } from '../../../../../components/sending-setup/ProviderCatalogModal.tsx'

export const Route = createLazyFileRoute('/workspaces/$workspaceId/settings/sending-providers/new')(
  {
    component: ProviderCatalogModal,
  },
)
