import { createLazyFileRoute } from '@tanstack/react-router'

import { AdSpendImportsPage } from '../../../../../pages/workspace/adSpend/imports.tsx'

export const Route = createLazyFileRoute('/workspaces/$workspaceId/analytics/ad-spend_/imports')({
  component: AdSpendImportsPage,
})
