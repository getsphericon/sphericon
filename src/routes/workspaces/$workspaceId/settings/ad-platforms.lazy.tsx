import { createLazyFileRoute } from '@tanstack/react-router'

import { AdPlatformsPage } from '../../../../pages/workspace/settings/ad-platforms.tsx'

export const Route = createLazyFileRoute('/workspaces/$workspaceId/settings/ad-platforms')({
  component: AdPlatformsPage,
})
