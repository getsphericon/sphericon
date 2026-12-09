import { ReactQueryDevtools } from '@tanstack/react-query-devtools'
import { TanStackRouterDevtools } from '@tanstack/react-router-devtools'

import type { AppRouter } from './router.ts'

export function Devtools({ router }: { router: AppRouter }) {
  return (
    <>
      <ReactQueryDevtools buttonPosition="top-right" />
      <TanStackRouterDevtools router={router} />
    </>
  )
}
