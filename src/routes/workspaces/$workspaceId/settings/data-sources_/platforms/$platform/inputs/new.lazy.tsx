import { createLazyFileRoute } from '@tanstack/react-router'

import { NewPlatformInputModal } from '../../../../../../../../pages/workspace/settings/NewPlatformInputModal.tsx'

export const Route = createLazyFileRoute(
  '/workspaces/$workspaceId/settings/data-sources_/platforms/$platform/inputs/new',
)({
  component: NewPlatformInputModal,
})
