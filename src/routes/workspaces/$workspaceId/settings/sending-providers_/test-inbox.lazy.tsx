import { createLazyFileRoute } from '@tanstack/react-router'

import { TestInboxPage } from '../../../../../pages/workspace/settings/test-inbox.tsx'

export const Route = createLazyFileRoute(
  '/workspaces/$workspaceId/settings/sending-providers_/test-inbox',
)({
  component: TestInboxPage,
})
