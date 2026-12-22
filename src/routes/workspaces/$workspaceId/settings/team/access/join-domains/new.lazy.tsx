import { createLazyFileRoute } from '@tanstack/react-router'

import { NewJoinDomainModal } from '../../../../../../../pages/workspace/JoinDomainsSection.tsx'

export const Route = createLazyFileRoute(
  '/workspaces/$workspaceId/settings/team/access/join-domains/new',
)({
  component: NewJoinDomainModal,
})
