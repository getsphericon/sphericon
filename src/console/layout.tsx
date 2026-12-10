import { Avatar, Group, Menu, NavLink, Stack, Text, UnstyledButton } from '@mantine/core'
import {
  IconChevronDown,
  IconHome,
  IconLogout,
  IconMailPlus,
  IconServer,
  IconSettings,
  IconStack2,
  IconUsers,
} from '@tabler/icons-react'
import { useQuery, useQueryClient } from '@tanstack/react-query'
import { useNavigate, useRouteContext } from '@tanstack/react-router'
import { useEffect } from 'react'
import { useTranslation } from 'react-i18next'

import { MenuItemLink, NavLinkLink } from '../components/RouterLink.tsx'
import { STAFF_JOBS_URL } from '../generated/serverPages.ts'
import {
  staffAuthLogoutMutation,
  staffMeGetOptions,
} from '../generated/staff/@tanstack/react-query.gen.ts'
import { StaffPermission } from '../generated/staff/types.gen.ts'
import { useResourceMutation } from '../hooks/useResourceMutation.ts'
import { DashboardShell } from '../layouts/DashboardShell.tsx'
import { Route as consoleWorkspacesRoute } from '../routes/console/_authed/_enterprise/workspaces.index.tsx'
import { Route as consoleAccountRoute } from '../routes/console/_authed/account.tsx'
import { Route as consoleHomeRoute } from '../routes/console/_authed/index.tsx'
import { Route as consoleInstanceRoute } from '../routes/console/_authed/instance.tsx'
import { Route as consoleInvitationsRoute } from '../routes/console/_authed/invitations.tsx'
import { Route as consoleJobsRoute } from '../routes/console/_authed/jobs.tsx'
import { Route as consoleMembersRoute } from '../routes/console/_authed/members.tsx'
import { Route as consoleAuthedRoute } from '../routes/console/_authed/route.tsx'
import { Route as consoleSignupItemsRoute } from '../routes/console/_authed/signup-items.index.tsx'
import { Route as consoleLoginRoute } from '../routes/console/login.tsx'
import { hasErrorStatus } from '../utils/apiErrors.ts'
import { resourceIcons } from '../utils/resourceIcons.ts'
import { InstanceNotice } from './InstanceNotice.tsx'
import { useStaffAccess } from './useStaffAccess.ts'

// The Workspaces section is available to licensed Staff with the viewing grant.
// Their console opens there, so it needs no separate Home link.
function ConsoleNavbar() {
  const { t } = useTranslation()
  const { enterprise } = useRouteContext({ from: consoleAuthedRoute.id })
  const can = useStaffAccess()
  const showWorkspaces = enterprise && can(StaffPermission.WORKSPACES_READ)

  return (
    <Stack gap={0}>
      {showWorkspaces ? null : (
        <NavLinkLink
          to={consoleHomeRoute.to}
          label={t(($) => $.console.nav.home)}
          leftSection={<IconHome size={18} />}
          activeOptions={{ exact: true }}
        />
      )}
      {(can(StaffPermission.SIGNUP_ITEMS_READ) || can(StaffPermission.SIGNUP_ITEMS_WRITE)) && (
        <NavLinkLink
          to={consoleSignupItemsRoute.to}
          label={t(($) => $.console.nav.signupItems)}
          leftSection={<resourceIcons.signupItem size={18} />}
        />
      )}
      {(can(StaffPermission.INSTANCE_SETTINGS_READ) ||
        can(StaffPermission.INSTANCE_SETTINGS_WRITE) ||
        can(StaffPermission.INSTANCE_AUDIT_LOG_READ) ||
        can(StaffPermission.INSTANCE_ACTIVITY_DESTINATION_WRITE)) && (
        <NavLinkLink
          to={consoleInstanceRoute.to}
          label={t(($) => $.console.nav.instance)}
          leftSection={<IconServer size={18} />}
        />
      )}
      {(can(StaffPermission.STAFF_INVITATIONS_READ) ||
        can(StaffPermission.STAFF_INVITATIONS_CREATE)) && (
        <NavLinkLink
          to={consoleInvitationsRoute.to}
          label={t(($) => $.console.invitations.title)}
          leftSection={<IconMailPlus size={18} />}
        />
      )}
      {can(StaffPermission.STAFF_MEMBERS_READ) && (
        <NavLinkLink
          to={consoleMembersRoute.to}
          label={t(($) => $.console.members.title)}
          leftSection={<IconUsers size={18} />}
        />
      )}
      {showWorkspaces && (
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

function ConsoleJobsLink() {
  const { t } = useTranslation()
  const can = useStaffAccess()

  if (!can(StaffPermission.JOBS_READ)) {
    return null
  }

  const label = t(($) => $.console.nav.jobs)
  const icon = <IconStack2 size={18} />
  const riverAccess =
    can(StaffPermission.JOBS_RETRY) &&
    can(StaffPermission.JOBS_CANCEL) &&
    can(StaffPermission.JOBS_DELETE) &&
    can(StaffPermission.QUEUES_WRITE)

  return riverAccess ? (
    <NavLink href={STAFF_JOBS_URL} label={label} leftSection={icon} />
  ) : (
    <NavLinkLink to={consoleJobsRoute.to} label={label} leftSection={icon} />
  )
}

export function ConsoleLayout() {
  const navigate = useNavigate()
  const queryClient = useQueryClient()
  // A Staff member's grants and session can change while this console stays open.
  const session = useQuery({ ...staffMeGetOptions(), retry: false, refetchInterval: 30_000 })
  const expired = hasErrorStatus(session.error, [401, 404])

  useEffect(() => {
    if (expired) {
      queryClient.clear()
      void navigate({ to: consoleLoginRoute.to, replace: true })
    }
  }, [expired, navigate, queryClient])

  if (expired) {
    return null
  }

  return (
    <DashboardShell
      sidebar={<ConsoleNavbar />}
      sidebarBottom={<ConsoleJobsLink />}
      headerRight={<StaffMenu />}
      banner={<InstanceNotice />}
    />
  )
}
