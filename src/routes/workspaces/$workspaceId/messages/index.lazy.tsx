import { createLazyFileRoute } from '@tanstack/react-router'

import { MessagesListPage } from '../../../../pages/messages/list.tsx'

export const Route = createLazyFileRoute('/workspaces/$workspaceId/messages/')({
  component: MessagesListPage,
})
