import { createFileRoute, redirect } from '@tanstack/react-router'

import { orSignIn, requireUser } from '../../currentUser.ts'
import { getSiteFirstOrganizationGetQueryOptions } from '../../generated/site-orval/site-user/site-user.ts'
import { i18n } from '../../i18n.ts'
import { pageHead } from '../../utils/pageHead.ts'
import { Route as rootRoute } from '../__root.tsx'

export const Route = createFileRoute('/sign-up_/organization')({
  // A User who is to name their Organization stays; anyone else goes on to the app, whose own
  // guard decides where. The guards import this route, so the way on is the root.
  beforeLoad: async ({ context }) => {
    await requireUser(context.queryClient)
    const first = await orSignIn(
      context.queryClient.query(getSiteFirstOrganizationGetQueryOptions()),
    )
    if (!first.due) {
      throw redirect({ to: rootRoute.to })
    }
  },
  head: (context) =>
    pageHead(
      context,
      i18n.t(($) => $.pageTitles.nameOrganization),
    ),
})
