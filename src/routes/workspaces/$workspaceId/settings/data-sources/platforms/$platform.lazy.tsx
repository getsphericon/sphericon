import { createLazyFileRoute } from '@tanstack/react-router'

import { PlatformSourcePage } from '../../../../../../pages/workspace/settings/platform-source.tsx'

export const Route = createLazyFileRoute(
  '/workspaces/$workspaceId/settings/data-sources/platforms/$platform',
)({
  component: PlatformSourcePage,
})
