import { createFileRoute, redirect } from '@tanstack/react-router'
import { z } from 'zod'

import { i18n } from '../i18n.ts'
import { signinErrorParam } from '../searchSchemas.ts'
import { isSignedIn } from '../signedIn.ts'
import { pageHead } from '../utils/pageHead.ts'
import { zReturnPath } from '../utils/returnPath.ts'
import { Route as rootRoute } from './__root.tsx'

export const Route = createFileRoute('/sign-in')({
  staticData: { providesMain: true },

  validateSearch: z.object({
    // A same-origin path to return to after signing in.
    redirect: zReturnPath,
    // Why a sign-in with a provider did not start a session (set by the server's callback).
    error: signinErrorParam,
  }),
  // A signed-in visitor goes on to the app (or where they were headed). A provider sign-in coming
  // back with an error stays to see why sign-in failed.
  beforeLoad: async ({ context, search }) => {
    if (search.error || !(await isSignedIn(context.queryClient))) {
      return
    }
    if (search.redirect) {
      throw redirect({ href: search.redirect })
    }
    throw redirect({ to: rootRoute.to })
  },
  head: (context) =>
    pageHead(
      context,
      i18n.t(($) => $.login.title),
    ),
})
