import { Stack } from '@mantine/core'
import { Outlet } from '@tanstack/react-router'

// Reports share the navigation in the workspace sidebar; each report heads its page with its title.
export function AnalyticsLayout() {
  // The section grows into the main area's free height, so a report that is empty as a whole
  // centers its CenteredEmptyState in what is left below the window.
  return (
    <Stack flex={1}>
      <Outlet />
    </Stack>
  )
}
