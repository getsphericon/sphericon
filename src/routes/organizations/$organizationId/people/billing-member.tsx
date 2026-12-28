import { createFileRoute } from '@tanstack/react-router'

import { i18n } from '../../../../i18n.ts'
import { pageHead } from '../../../../utils/pageHead.ts'

export const Route = createFileRoute('/organizations/$organizationId/people/billing-member')({
  head: (context) =>
    pageHead(
      context,
      i18n.t(($) => $.organization.people.inviteBilling),
      context.match.context.organization.name,
    ),
})
