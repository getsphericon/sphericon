import { Text } from '@mantine/core'
import { useQuery } from '@tanstack/react-query'

import { RunningVersion } from '../components/HelpMenu.tsx'
import { UpdateBanner } from '../components/UpdateBanner.tsx'
import { UserMenu } from '../components/UserMenu.tsx'
import { getSiteUserGetMeQueryOptions } from '../generated/site-orval/site-user/site-user.ts'
import { Route as organizationRoute } from '../routes/organizations/$organizationId/route.tsx'
import { DashboardShell } from './DashboardShell.tsx'
import { OrganizationHoldBanner } from './OrganizationHoldBanner.tsx'
import { OrganizationNavbar } from './OrganizationNavbar.tsx'

// OrganizationLayout is the shell of an Organization's pages (ADR 0411): its name over their
// navigation, no Workspace's menu, since they are of no Workspace.
export function OrganizationLayout() {
  const { organizationId } = organizationRoute.useParams()
  // The name as the User's own answer lists it now, so a rename shows at once.
  const me = useQuery(getSiteUserGetMeQueryOptions()).data
  const name = me?.organizations.find(({ id }) => id === organizationId)?.name

  return (
    <DashboardShell
      context={
        <Text fz="h4" fw="bold" px="sm" py="xs" truncate>
          {name}
        </Text>
      }
      sidebar={<OrganizationNavbar organizationId={organizationId} />}
      person={<UserMenu />}
      version={<RunningVersion />}
      banner={
        <>
          <UpdateBanner />
          <OrganizationHoldBanner organizationId={organizationId} />
        </>
      }
    />
  )
}
