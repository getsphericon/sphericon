import { ReactQueryDevtools } from '@tanstack/react-query-devtools'
import { TanStackRouterDevtools } from '@tanstack/react-router-devtools'

import type { AppRouter } from './router.ts'

// TODO: Once TanStack Devtools ships https://github.com/solidjs/solid/pull/5366, retest the
// combined panel by cancelling the tracking host form and checking that the page still responds.
export function Devtools({ router }: { router: AppRouter }) {
  return (
    <>
      <ReactQueryDevtools buttonPosition="top-right" />
      <TanStackRouterDevtools router={router} />
    </>
  )
}
