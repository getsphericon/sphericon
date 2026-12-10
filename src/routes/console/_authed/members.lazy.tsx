import { createLazyFileRoute } from '@tanstack/react-router'

import { ConsoleMembersPage } from '../../../console/members.tsx'

export const Route = createLazyFileRoute('/console/_authed/members')({
  component: ConsoleMembersPage,
})
