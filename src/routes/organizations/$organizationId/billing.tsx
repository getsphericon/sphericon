import { createFileRoute, notFound } from '@tanstack/react-router'

import { i18n } from '../../../i18n.ts'
import { pageHead } from '../../../utils/pageHead.ts'

// The Organization's Billing page (ADR 0411), for either role, on an installation configured for the
// Account link: without one there is no page.
export const Route = createFileRoute('/organizations/$organizationId/billing')({
  beforeLoad: ({ context }) => {
    if (!context.organization.accountLinkAvailable) {
      throw notFound()
    }
  },
  head: (context) =>
    pageHead(
      context,
      i18n.t(($) => $.organization.billing),
      context.match.context.organization.name,
    ),
})
