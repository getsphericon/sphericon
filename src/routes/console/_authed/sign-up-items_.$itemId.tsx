import { createFileRoute } from '@tanstack/react-router'

import { i18n } from '../../../i18n.ts'
import { pageHead } from '../../../utils/pageHead.ts'
import { preload } from '../../../utils/preload.ts'

export const Route = createFileRoute('/console/_authed/sign-up-items_/$itemId')({
  // The item and its versions are fetched while the link is hovered; a failure is left to the
  // page, which shows it inline. The Staff client is imported here, as in the Staff console's guard, so
  // it stays out of the app's entry chunk.
  loader: async ({ context, params }) => {
    const { getStaffSignUpItemsGetQueryOptions, getStaffSignUpItemsListVersionsQueryOptions } =
      await import('../../../generated/staff-orval/staffmember-signup-items/staffmember-signup-items.ts')
    await Promise.all([
      preload(context.queryClient, getStaffSignUpItemsGetQueryOptions(params.itemId)),
      preload(context.queryClient, getStaffSignUpItemsListVersionsQueryOptions(params.itemId)),
    ])
  },
  head: (context) =>
    pageHead(
      context,
      i18n.t(($) => $.pageTitles.signupItem),
    ),
})
