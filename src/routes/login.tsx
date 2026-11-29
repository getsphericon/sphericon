import { createFileRoute, redirect } from '@tanstack/react-router'
import { z } from 'zod'

import { signinErrorParam } from '../searchSchemas.ts'
import { isSignedIn } from '../signedIn.ts'
import { zReturnPath } from '../utils/returnPath.ts'
import { Route as rootRoute } from './__root.tsx'

export const Route = createFileRoute('/login')({
  staticData: { providesMain: true },

  validateSearch: z.object({
    // A same-origin path to return to after signing in.
    redirect: zReturnPath,
    // Why a sign-in with a provider did not start a session (set by the server's callback).
    error: signinErrorParam,
    // The Second factor challenge of a provider sign-in (set by the server's callback).
    challenge: z.string().optional().catch(undefined),
  }),
  // A signed-in visitor goes on to the app (or where they were headed). A provider sign-in coming
  // back with an error or a Second factor challenge stays: it is still finishing a sign-in.
  beforeLoad: async ({ context, search }) => {
    if (search.error || search.challenge || !(await isSignedIn(context.queryClient))) {
      return
    }
    if (search.redirect) {
      throw redirect({ href: search.redirect })
    }
    throw redirect({ to: rootRoute.to })
  },
})
