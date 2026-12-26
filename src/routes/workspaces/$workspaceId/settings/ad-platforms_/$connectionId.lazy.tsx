import { createLazyFileRoute } from '@tanstack/react-router'

import { AdPlatformConnectionPage } from '../../../../../pages/workspace/settings/ad-platform-connection.tsx'

export const Route = createLazyFileRoute(
  '/workspaces/$workspaceId/settings/ad-platforms_/$connectionId',
)({
  component: AdPlatformConnectionPage,
})
