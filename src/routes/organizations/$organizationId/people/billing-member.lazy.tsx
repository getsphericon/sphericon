import { createLazyFileRoute } from '@tanstack/react-router'

import { InviteBillingMemberModal } from '../../../../pages/organization/InviteBillingMember.tsx'

export const Route = createLazyFileRoute('/organizations/$organizationId/people/billing-member')({
  component: InviteBillingMemberModal,
})
