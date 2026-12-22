import { createLazyFileRoute } from '@tanstack/react-router'

import { NewSendingDomainModal } from '../../../../../pages/workspace/SendingDomainsSection.tsx'

export const Route = createLazyFileRoute('/workspaces/$workspaceId/settings/domains/new')({
  component: NewSendingDomainModal,
})
