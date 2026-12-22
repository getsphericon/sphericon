import { createLazyFileRoute } from '@tanstack/react-router'

import { NewPersonalTokenModal } from '../../../../../../pages/workspace/PersonalTokensSection.tsx'

export const Route = createLazyFileRoute(
  '/workspaces/$workspaceId/settings/api-keys/personal-tokens/new',
)({
  component: NewPersonalTokenModal,
})
