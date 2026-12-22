import { createLazyFileRoute } from '@tanstack/react-router'

import { NewOnsiteFormModal } from '../../../../pages/onsiteForms/create.tsx'

export const Route = createLazyFileRoute('/workspaces/$workspaceId/onsite-forms/new')({
  component: NewOnsiteFormModal,
})
