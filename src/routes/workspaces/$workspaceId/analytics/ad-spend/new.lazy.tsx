import { createLazyFileRoute } from '@tanstack/react-router'

import { NewAdSpendModal } from '../../../../../pages/workspace/adSpend/EntryModal.tsx'

export const Route = createLazyFileRoute('/workspaces/$workspaceId/analytics/ad-spend/new')({
  component: NewAdSpendModal,
})
