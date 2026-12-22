import { createLazyFileRoute } from '@tanstack/react-router'

import { BackendSourcePage } from '../../../../../pages/workspace/settings/backend-source.tsx'

export const Route = createLazyFileRoute('/workspaces/$workspaceId/settings/data-sources_/backend')(
  {
    component: BackendSourcePage,
  },
)
