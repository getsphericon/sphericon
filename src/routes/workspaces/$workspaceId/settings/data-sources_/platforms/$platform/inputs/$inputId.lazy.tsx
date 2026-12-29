import { createLazyFileRoute } from '@tanstack/react-router'

import { PlatformInputModal } from '../../../../../../../../pages/workspace/settings/platform-source.tsx'

export const Route = createLazyFileRoute(
  '/workspaces/$workspaceId/settings/data-sources_/platforms/$platform/inputs/$inputId',
)({
  component: PlatformInputModal,
})
