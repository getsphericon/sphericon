import { createLazyFileRoute } from '@tanstack/react-router'

import { NewAutomationModal } from '../../../../pages/automations/create.tsx'

export const Route = createLazyFileRoute('/workspaces/$workspaceId/automations/new')({
  component: NewAutomationModal,
})
