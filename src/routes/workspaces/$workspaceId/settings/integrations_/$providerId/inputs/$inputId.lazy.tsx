import { createLazyFileRoute } from '@tanstack/react-router'

import { PlatformInputModal } from '../../../../../../../pages/workspace/settings/platform-source.tsx'

export const Route = createLazyFileRoute(
  '/workspaces/$workspaceId/settings/integrations_/$providerId/inputs/$inputId',
)({
  component: PlatformInputModal,
})
