import { createLazyFileRoute } from '@tanstack/react-router'

import { CampaignsPage } from '../../../../pages/workspace/analytics/campaigns.tsx'

export const Route = createLazyFileRoute('/workspaces/$workspaceId/analytics/campaigns')({
  component: CampaignsPage,
})
