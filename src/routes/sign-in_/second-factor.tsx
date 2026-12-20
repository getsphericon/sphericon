import { createFileRoute, redirect } from '@tanstack/react-router'
import { z } from 'zod'

import { i18n } from '../../i18n.ts'
import { pageHead } from '../../utils/pageHead.ts'
import { zReturnPath } from '../../utils/returnPath.ts'
import { Route as loginRoute } from '../sign-in.tsx'

declare module '@tanstack/react-router' {
  interface HistoryState {
    signinEmail?: string | undefined
    secondFactorChallenge?: string | undefined
  }
}

export const Route = createFileRoute('/sign-in_/second-factor')({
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
  head: (context) =>
    pageHead(
      context,
      i18n.t(($) => $.login.secondStepTitle),
    ),
})
