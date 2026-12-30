import { createLazyFileRoute } from '@tanstack/react-router'

import { TopicsListPage } from '../../../../pages/topics/list.tsx'

export const Route = createLazyFileRoute('/workspaces/$workspaceId/settings/topics')({
  component: TopicsListPage,
})
