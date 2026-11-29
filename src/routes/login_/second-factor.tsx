import { createFileRoute, redirect } from '@tanstack/react-router'
import { z } from 'zod'

import { zReturnPath } from '../../utils/returnPath.ts'
import { Route as loginRoute } from '../login.tsx'

declare module '@tanstack/react-router' {
  interface HistoryState {
    signinEmail?: string | undefined
    secondFactorChallenge?: string | undefined
  }
}

export const Route = createFileRoute('/login_/second-factor')({
  staticData: { providesMain: true },
  validateSearch: z.object({
    challenge: z.string().optional().catch(undefined),
    redirect: zReturnPath,
  }),
  beforeLoad: ({ search, location }) => {
    if (!search.challenge && !location.state.secondFactorChallenge) {
      throw redirect({ to: loginRoute.to, search: { redirect: search.redirect }, replace: true })
    }
  },
})
