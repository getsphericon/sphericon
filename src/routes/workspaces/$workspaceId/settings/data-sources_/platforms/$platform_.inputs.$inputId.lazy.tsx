import { createLazyFileRoute } from '@tanstack/react-router'

import { PlatformInputPage } from '../../../../../../pages/workspace/settings/platform-source.tsx'

export const Route = createLazyFileRoute(
  '/workspaces/$workspaceId/settings/data-sources_/platforms/$platform_/inputs/$inputId',
)({
  component: PlatformInputPage,
})
