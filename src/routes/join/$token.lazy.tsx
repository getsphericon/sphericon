import { createLazyFileRoute } from '@tanstack/react-router'

import { JoinWorkspacePage } from '../../pages/join/join.tsx'

export const Route = createLazyFileRoute('/join/$token')({
  component: JoinWorkspacePage,
})
