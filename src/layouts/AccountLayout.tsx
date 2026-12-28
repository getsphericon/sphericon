import { Box } from '@mantine/core'
import { Outlet } from '@tanstack/react-router'

import { RunningVersion } from '../components/HelpMenu.tsx'
import { UpdateBanner } from '../components/UpdateBanner.tsx'
import { UserMenu } from '../components/UserMenu.tsx'
import { AccountNavbar } from './AccountNavbar.tsx'
import { DashboardShell } from './DashboardShell.tsx'

// The width of every account page: its forms and rows read as one column, as wide on each page.
const ACCOUNT_PAGE_WIDTH = 640

// AccountLayout is the shell for workspace-independent account pages (profile,
// and future account-level settings): account sidebar, no Workspace menu.
export function AccountLayout() {
  return (
    <DashboardShell
      sidebar={<AccountNavbar />}
      person={<UserMenu />}
      version={<RunningVersion />}
      banner={<UpdateBanner />}
      content={
        <Box maw={ACCOUNT_PAGE_WIDTH}>
          <Outlet />
        </Box>
      }
    />
  )
}
