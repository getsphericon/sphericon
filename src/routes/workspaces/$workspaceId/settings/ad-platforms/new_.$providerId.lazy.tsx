import { createLazyFileRoute } from '@tanstack/react-router'

import { NewAdPlatformConnectionModal } from '../../../../../pages/workspace/settings/ad-platforms.tsx'

export const Route = createLazyFileRoute(
  '/workspaces/$workspaceId/settings/ad-platforms/new_/$providerId',
)({
  component: NewAdPlatformConnectionModal,
})
