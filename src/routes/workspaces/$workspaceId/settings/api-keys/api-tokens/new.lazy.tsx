import { createLazyFileRoute } from '@tanstack/react-router'

import { NewApiTokenModal } from '../../../../../../pages/workspace/ApiKeysSection.tsx'

export const Route = createLazyFileRoute(
  '/workspaces/$workspaceId/settings/api-keys/api-tokens/new',
)({
  component: NewApiTokenModal,
})
