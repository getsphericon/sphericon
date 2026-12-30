import { createLazyFileRoute } from '@tanstack/react-router'

import { NewResultModal } from '../../../../../pages/workspace/analytics/NewResultModal.tsx'

export const Route = createLazyFileRoute('/workspaces/$workspaceId/analytics/results/new')({
  component: NewResultModal,
})
