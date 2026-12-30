import { createLazyFileRoute } from '@tanstack/react-router'

import { ResultsPage } from '../../../../pages/workspace/analytics/results.tsx'

export const Route = createLazyFileRoute('/workspaces/$workspaceId/analytics/results')({
  component: ResultsPage,
})
