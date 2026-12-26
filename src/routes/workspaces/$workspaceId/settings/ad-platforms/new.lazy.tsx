import { createLazyFileRoute } from '@tanstack/react-router'

import { AdPlatformCatalogModal } from '../../../../../pages/workspace/settings/ad-platforms.tsx'

export const Route = createLazyFileRoute('/workspaces/$workspaceId/settings/ad-platforms/new')({
  component: AdPlatformCatalogModal,
})
