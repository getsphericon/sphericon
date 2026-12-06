import { createLazyFileRoute } from '@tanstack/react-router'

import { DeliverabilityPage } from '../../../../../pages/workspace/analytics/email/deliverability.tsx'

export const Route = createLazyFileRoute('/workspaces/$workspaceId/analytics/email/deliverability')(
  {
    component: DeliverabilityPage,
  },
)
