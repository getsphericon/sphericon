import { createLazyFileRoute } from '@tanstack/react-router'

import { NewContactModal } from '../../../../pages/contacts/resource.tsx'

export const Route = createLazyFileRoute('/workspaces/$workspaceId/contacts/new')({
  component: NewContactModal,
})
