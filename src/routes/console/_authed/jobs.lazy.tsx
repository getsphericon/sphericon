import { createLazyFileRoute } from '@tanstack/react-router'

import { ConsoleJobsPage } from '../../../console/jobs.tsx'

export const Route = createLazyFileRoute('/console/_authed/jobs')({
  component: ConsoleJobsPage,
})
