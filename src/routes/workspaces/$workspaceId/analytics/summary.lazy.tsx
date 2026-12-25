import { createLazyFileRoute } from '@tanstack/react-router'

import { SummaryPage } from '../../../../pages/workspace/analytics/summary.tsx'

export const Route = createLazyFileRoute('/workspaces/$workspaceId/analytics/summary')({
  component: SummaryPage,
})
