import { createFileRoute, notFound } from '@tanstack/react-router'

import { NotFoundPage } from '../../../components/NotFoundPage.tsx'
import { requireUser } from '../../../currentUser.ts'
import { requireWorkspaces } from '../../../guards.ts'

// The pages of an Organization (ADR 0411), for who has a role in it, with a Membership or without.
// A page only an Organization Owner opens leaves the refusal of a Billing member to its read; the
// sidebar and the menus lead a Billing member to Billing alone.
export const Route = createFileRoute('/organizations/$organizationId')({
  staticData: { providesMain: true },
  notFoundComponent: NotFoundPage,
  beforeLoad: async ({ context, params, location }) => {
    await requireWorkspaces(context.queryClient, location.href)
    const me = await requireUser(context.queryClient)
    const organization = me.organizations.find(({ id }) => id === params.organizationId)
    if (!organization) {
      throw notFound()
    }
    return { organization }
  },
})
