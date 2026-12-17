import { createLazyFileRoute } from '@tanstack/react-router'

import { MakeSourcePage } from '../../../../../pages/workspace/settings/make-source.tsx'

export const Route = createLazyFileRoute('/workspaces/$workspaceId/settings/data-sources/make')({
  component: MakeSourcePage,
})
