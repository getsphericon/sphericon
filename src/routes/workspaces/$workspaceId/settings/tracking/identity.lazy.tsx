import { createLazyFileRoute } from '@tanstack/react-router'

import { TrackingIdentityPage } from '../../../../../pages/workspace/settings/tracking-identity.tsx'

export const Route = createLazyFileRoute('/workspaces/$workspaceId/settings/tracking/identity')({
  component: TrackingIdentityPage,
})
