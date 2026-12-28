import { Menu, NavLink, Stack } from '@mantine/core'
import {
  IconHome,
  IconLogout,
  IconMailPlus,
  IconServer,
  IconSettings,
  IconStack2,
  IconUsers,
} from '@tabler/icons-react'
import { useRouteContext } from '@tanstack/react-router'
import { useTranslation } from 'react-i18next'

import { consoleSection } from '#edition/console.ts'

import { ColorSchemeMenuItem } from '../components/ColorSchemeMenuItem.tsx'
import { Icon } from '../components/Icon.tsx'
import { IdentityButton } from '../components/IdentityButton.tsx'
import { MenuItemLink, NavLinkLink } from '../components/RouterLink.tsx'
import { STAFF_JOBS_URL } from '../generated/serverPages.ts'
import { StaffPermission } from '../generated/staff-orval/models.ts'
import { useStaffSessionDelete } from '../generated/staff-orval/staffmember-auth/staffmember-auth.ts'
import { useMutationFeedback } from '../hooks/useMutationFeedback.ts'
import { DashboardShell } from '../layouts/DashboardShell.tsx'
import { Route as consoleAccountRoute } from '../routes/console/_authed/account.tsx'
import { Route as consoleHomeRoute } from '../routes/console/_authed/index.tsx'
import { Route as consoleInstanceRoute } from '../routes/console/_authed/instance.tsx'
import { Route as consoleInvitationsRoute } from '../routes/console/_authed/invitations.tsx'
import { Route as consoleJobsRoute } from '../routes/console/_authed/jobs.tsx'
import { Route as consoleMembersRoute } from '../routes/console/_authed/members.tsx'
import { Route as consoleAuthedRoute } from '../routes/console/_authed/route.tsx'
import { Route as consoleSignupItemsRoute } from '../routes/console/_authed/sign-up-items.tsx'
import { resourceIcons } from '../utils/resourceIcons.ts'
import { InstanceNotice } from './InstanceNotice.tsx'
import { SignupItemsNotice } from './SignupItemsNotice.tsx'
import { useStaffAccess } from './useStaffAccess.ts'

function ConsoleJobsLink() {
  const { t } = useTranslation()
  const can = useStaffAccess()

  if (!can(StaffPermission.jobsread)) {
    return null
  }

  const label = t(($) => $.console.nav.jobs)
  const icon = <Icon icon={IconStack2} />
  const riverAccess =
    can(StaffPermission.jobsretry) &&
    can(StaffPermission.jobscancel) &&
    can(StaffPermission.jobsdelete) &&
    can(StaffPermission.queueswrite)

  return riverAccess ? (
    <NavLink href={STAFF_JOBS_URL} label={label} leftSection={icon} />
  ) : (
    <NavLinkLink to={consoleJobsRoute.to} label={label} leftSection={icon} />
  )
}

// A console that offers its Edition's section opens there, so it needs no separate Home link.
function ConsoleNavbar() {
  const { t } = useTranslation()
  const { features } = useRouteContext({ from: consoleAuthedRoute.id })
  const can = useStaffAccess()
  const section = consoleSection?.offered({ features, can }) ? consoleSection : undefined

  return (
    <Stack gap={0}>
      {section ? null : (
        <NavLinkLink
          to={consoleHomeRoute.to}
          label={t(($) => $.console.nav.home)}
          leftSection={<Icon icon={IconHome} />}
          activeOptions={{ exact: true }}
        />
      )}
      {(can(StaffPermission.signup_itemsread) || can(StaffPermission.signup_itemswrite)) && (
        <NavLinkLink
          to={consoleSignupItemsRoute.to}
          label={t(($) => $.console.nav.signupItems)}
          leftSection={<Icon icon={resourceIcons.signupItem} />}
        />
      )}
      {(can(StaffPermission.instance_settingsread) ||
        can(StaffPermission.instance_settingswrite) ||
        can(StaffPermission.instance_audit_logread) ||
        can(StaffPermission.instance_activity_destinationwrite)) && (
        <NavLinkLink
          to={consoleInstanceRoute.to}
          label={t(($) => $.console.nav.instance)}
          leftSection={<Icon icon={IconServer} />}
        />
      )}
      {(can(StaffPermission.staff_invitationsread) ||
        can(StaffPermission.staff_invitationscreate)) && (
        <NavLinkLink
          to={consoleInvitationsRoute.to}
          label={t(($) => $.console.invitations.title)}
          leftSection={<Icon icon={IconMailPlus} />}
        />
      )}
      {can(StaffPermission.staff_membersread) && (
        <NavLinkLink
          to={consoleMembersRoute.to}
          label={t(($) => $.console.members.title)}
          leftSection={<Icon icon={IconUsers} />}
        />
      )}
      {section && <section.NavLink />}
      <ConsoleJobsLink />
    </Stack>
  )
}

function StaffMenu() {
  const actionFeedback = useMutationFeedback()

  const { t } = useTranslation()
  const { staff } = useRouteContext({ from: consoleAuthedRoute.id })

  const logoutMutation = useStaffSessionDelete({
    mutation: {
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.console.menu.logoutErrorTitle),
        ),
    },
  })

  return (
    <Menu position="top-start" width="target">
      <Menu.Target>
        <IdentityButton label={t(($) => $.userMenu.label)} name={staff.email} />
      </Menu.Target>
      <Menu.Dropdown>
        <MenuItemLink to={consoleAccountRoute.to} leftSection={<Icon icon={IconSettings} />}>
          {t(($) => $.console.account.title)}
        </MenuItemLink>
        <Menu.Divider />
        <ColorSchemeMenuItem />
        <Menu.Item leftSection={<Icon icon={IconLogout} />} onClick={() => logoutMutation.mutate()}>
          {t(($) => $.console.menu.logout)}
        </Menu.Item>
      </Menu.Dropdown>
    </Menu>
  )
}

export function ConsoleLayout() {
  return (
    <DashboardShell
      sidebar={<ConsoleNavbar />}
      person={<StaffMenu />}
      banner={
        <>
          <InstanceNotice />
          <SignupItemsNotice />
        </>
      }
    />
  )
}
