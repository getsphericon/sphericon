import { createLazyFileRoute } from '@tanstack/react-router'

import { HttpApiSourcePage } from '../../../../../pages/workspace/settings/http-api-source.tsx'

export const Route = createLazyFileRoute(
  '/workspaces/$workspaceId/settings/data-sources_/http-api',
)({
  component: HttpApiSourcePage,
})
