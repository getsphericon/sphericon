import { createLazyFileRoute } from '@tanstack/react-router'

import { AdSpendEntryModal } from '../../../../../../pages/workspace/adSpend/EntryModal.tsx'

export const Route = createLazyFileRoute(
  '/workspaces/$workspaceId/analytics/ad-spend/entries/$entryId',
)({
  component: AdSpendEntryModal,
})
