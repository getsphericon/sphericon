import { createLazyFileRoute } from '@tanstack/react-router'

import { AdLinksPage } from '../../../../pages/workspace/analytics/adLinks.tsx'

export const Route = createLazyFileRoute('/workspaces/$workspaceId/analytics/ad-links')({
  component: AdLinksPage,
})
