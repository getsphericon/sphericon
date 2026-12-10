import { Avatar, Group, Menu, NavLink, Stack, Text, UnstyledButton } from '@mantine/core'
import {
  IconChevronDown,
  IconHome,
  IconLogout,
  IconSettings,
  IconStack2,
  IconServer,
} from '@tabler/icons-react'
import { useQueryClient } from '@tanstack/react-query'
import { useNavigate, useRouteContext } from '@tanstack/react-router'
import { useTranslation } from 'react-i18next'

import { MenuItemLink, NavLinkLink } from '../components/RouterLink.tsx'
import { STAFF_JOBS_URL } from '../generated/serverPages.ts'
import { staffAuthLogoutMutation } from '../generated/staff/@tanstack/react-query.gen.ts'
import { useResourceMutation } from '../hooks/useResourceMutation.ts'
import { DashboardShell } from '../layouts/DashboardShell.tsx'
import { Route as consoleWorkspacesRoute } from '../routes/console/_authed/_enterprise/workspaces.index.tsx'
import { Route as consoleAccountRoute } from '../routes/console/_authed/account.tsx'
import { Route as consoleHomeRoute } from '../routes/console/_authed/index.tsx'
import { Route as consoleInstanceRoute } from '../routes/console/_authed/instance.tsx'
import { Route as consoleAuthedRoute } from '../routes/console/_authed/route.tsx'
import { Route as consoleSignupItemsRoute } from '../routes/console/_authed/signup-items.index.tsx'
import { Route as consoleLoginRoute } from '../routes/console/login.tsx'
import { resourceIcons } from '../utils/resourceIcons.ts'
import { InstanceNotice } from './InstanceNotice.tsx'

// The sections: the core ones on every Instance, the Enterprise ones only when the server serves
// them (the `staff` license, ADR 0063). A console with them opens on the Workspaces, so it has no
// home of its own to link to.
function ConsoleNavbar() {
  const { t } = useTranslation()
  const { enterprise } = useRouteContext({ from: consoleAuthedRoute.id })

  return (
    <Stack gap={0}>
      {enterprise ? null : (
        <NavLinkLink
          to={consoleHomeRoute.to}
          label={t(($) => $.console.nav.home)}
          leftSection={<IconHome size={18} />}
          activeOptions={{ exact: true }}
        />
      )}
      <NavLinkLink
        to={consoleSignupItemsRoute.to}
        label={t(($) => $.console.nav.signupItems)}
        leftSection={<resourceIcons.signupItem size={18} />}
      />
      <NavLinkLink
        to={consoleInstanceRoute.to}
        label={t(($) => $.console.nav.instance)}
        leftSection={<IconServer size={18} />}
      />
      {enterprise && (
        <NavLinkLink
          to={consoleWorkspacesRoute.to}
          label={t(($) => $.console.nav.workspaces)}
          leftSection={<resourceIcons.workspace size={18} />}
        />
      )}
    </Stack>
  )
}

function StaffMenu() {
  const { t } = useTranslation()
  const navigate = useNavigate()
  const queryClient = useQueryClient()
  const { staff } = useRouteContext({ from: consoleAuthedRoute.id })

  const logoutMutation = useResourceMutation({
    mutation: staffAuthLogoutMutation(),
    invalidate: false,
    errorTitle: t(($) => $.console.menu.logoutErrorTitle),
    onDone: async () => {
      queryClient.clear()
      await navigate({ to: consoleLoginRoute.to })
    },
  })

  return (
    <Menu position="bottom-end">
      <Menu.Target>
        <UnstyledButton>
          <Group gap="xs" wrap="nowrap">
            <Avatar color="initials" name={staff.email} />
            <Text size="sm" visibleFrom="sm">
              {staff.email}
            </Text>
            <IconChevronDown size={16} />
          </Group>
        </UnstyledButton>
      </Menu.Target>
      <Menu.Dropdown>
        <MenuItemLink to={consoleAccountRoute.to} leftSection={<IconSettings size={16} />}>
          {t(($) => $.console.account.title)}
        </MenuItemLink>
        <Menu.Item leftSection={<IconLogout size={16} />} onClick={() => logoutMutation.mutate({})}>
          {t(($) => $.console.menu.logout)}
        </Menu.Item>
      </Menu.Dropdown>
    </Menu>
  )
}

export function ConsoleLayout() {
  const { t } = useTranslation()

  return (
    <DashboardShell
      sidebar={<ConsoleNavbar />}
      sidebarBottom={
        <NavLink
          href={STAFF_JOBS_URL}
          label={t(($) => $.console.nav.jobs)}
          leftSection={<IconStack2 size={18} />}
        />
      }
      headerRight={<StaffMenu />}
      banner={<InstanceNotice />}
    />
  )
}
