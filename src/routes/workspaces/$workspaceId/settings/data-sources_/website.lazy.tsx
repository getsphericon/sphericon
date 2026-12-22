import { createLazyFileRoute } from '@tanstack/react-router'

import { WebsiteSourcePage } from '../../../../../pages/workspace/settings/website-source.tsx'

export const Route = createLazyFileRoute('/workspaces/$workspaceId/settings/data-sources_/website')(
  {
    component: WebsiteSourcePage,
  },
)
