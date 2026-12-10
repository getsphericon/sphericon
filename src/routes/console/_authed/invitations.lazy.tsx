import { createLazyFileRoute } from '@tanstack/react-router'

import { ConsoleInvitationsPage } from '../../../console/invitations.tsx'

export const Route = createLazyFileRoute('/console/_authed/invitations')({
  component: ConsoleInvitationsPage,
})
