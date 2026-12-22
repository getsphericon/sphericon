import { createLazyFileRoute } from '@tanstack/react-router'

import { NewBroadcastModal } from '../../../../pages/broadcasts/CreateBroadcastModal.tsx'

export const Route = createLazyFileRoute('/workspaces/$workspaceId/broadcasts/new')({
  component: NewBroadcastModal,
})
