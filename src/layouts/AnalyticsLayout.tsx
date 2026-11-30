import { Stack } from '@mantine/core'
import { Outlet, useMatches } from '@tanstack/react-router'

import { PageHeader } from '../components/PageHeader.tsx'
import { pageTitle } from '../utils/pageHead.ts'

// Reports share the section title and the navigation in the workspace sidebar.
export function AnalyticsLayout() {
  const title = useMatches({ select: pageTitle })

  // The section grows into the main area's free height, so a report that is empty as a whole
  // centers its CenteredEmptyState in what is left below the window.
  return (
    <Stack flex={1}>
      <PageHeader title={title} />
      <Outlet />
    </Stack>
  )
}
