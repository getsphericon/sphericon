import { createLazyFileRoute } from '@tanstack/react-router'

import { NewResultModal } from '../../../../../../pages/workspace/settings/NewResultModal.tsx'

export const Route = createLazyFileRoute('/workspaces/$workspaceId/settings/_general/results/new')({
  component: NewResultModal,
})
