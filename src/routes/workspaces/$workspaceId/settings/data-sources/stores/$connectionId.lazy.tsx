import { createLazyFileRoute } from '@tanstack/react-router'

import { StoreSourcePage } from '../../../../../../pages/workspace/settings/store-source.tsx'

export const Route = createLazyFileRoute(
  '/workspaces/$workspaceId/settings/data-sources/stores/$connectionId',
)({
  component: StoreSourcePage,
})
