import { createLazyFileRoute } from '@tanstack/react-router'

import { AdSpendPage } from '../../../../pages/workspace/adSpend/list.tsx'

export const Route = createLazyFileRoute('/workspaces/$workspaceId/analytics/ad-spend')({
  component: AdSpendPage,
})
