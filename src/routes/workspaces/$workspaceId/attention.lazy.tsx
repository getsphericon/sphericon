import { createLazyFileRoute } from '@tanstack/react-router'

import { AttentionPage } from '../../../pages/attention/page.tsx'

export const Route = createLazyFileRoute('/workspaces/$workspaceId/attention')({
  component: AttentionPage,
})
