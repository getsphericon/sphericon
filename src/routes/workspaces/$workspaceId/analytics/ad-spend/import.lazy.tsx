import { createLazyFileRoute } from '@tanstack/react-router'

import { AdSpendFileModal } from '../../../../../pages/workspace/adSpend/FileModal.tsx'

export const Route = createLazyFileRoute('/workspaces/$workspaceId/analytics/ad-spend/import')({
  component: AdSpendFileModal,
})
