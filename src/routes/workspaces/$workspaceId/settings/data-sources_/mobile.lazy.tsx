import { createLazyFileRoute } from '@tanstack/react-router'

import { MobileSourcePage } from '../../../../../pages/workspace/settings/mobile-source.tsx'

export const Route = createLazyFileRoute('/workspaces/$workspaceId/settings/data-sources_/mobile')({
  component: MobileSourcePage,
})
