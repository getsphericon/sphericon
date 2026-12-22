import { createLazyFileRoute } from '@tanstack/react-router'

import { NewSuppressionModal } from '../../../../pages/suppressions/list.tsx'

export const Route = createLazyFileRoute('/workspaces/$workspaceId/suppressions/new')({
  component: NewSuppressionModal,
})
