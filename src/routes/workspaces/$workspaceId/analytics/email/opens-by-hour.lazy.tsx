import { createLazyFileRoute } from '@tanstack/react-router'

import { OpensByHourPage } from '../../../../../pages/workspace/analytics/email/opensByHour.tsx'

export const Route = createLazyFileRoute('/workspaces/$workspaceId/analytics/email/opens-by-hour')({
  component: OpensByHourPage,
})
