import { createLazyFileRoute } from '@tanstack/react-router'

import { ConsoleAccountPage } from '../../../console/account.tsx'

export const Route = createLazyFileRoute('/console/_authed/account')({
  component: ConsoleAccountPage,
})
