import { Avatar, Box, Group, Menu, Text, UnstyledButton } from '@mantine/core'
import {
  IconChevronDown,
  IconExternalLink,
  IconLogout,
  IconSettings,
  IconUser,
} from '@tabler/icons-react'
import { useQuery } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'

import {
  siteUserGetMeOptions,
  siteWorkspacesAccountLinkMutation,
} from '../generated/site/@tanstack/react-query.gen.ts'
import { useLogout } from '../hooks/useLogout.ts'
import { useResourceMutation } from '../hooks/useResourceMutation.ts'
import { Route as profileRoute } from '../routes/account/index.tsx'
import { Route as settingsRoute } from '../routes/workspaces/$workspaceId/settings/index.tsx'
import { workspaceOptions } from '../utils/workspace.ts'
import { DeletedWorkspacesMenuSection } from './DeletedWorkspacesMenuSection.tsx'
import { MenuItemLink } from './RouterLink.tsx'

// The Account link of a Workspace that offers one (`accountLinkAvailable`): the server mints a
// short-lived token and names the page; the app only opens it.
function AccountLinkItem({ workspaceId }: { workspaceId: string }) {
  const { t } = useTranslation()
  const { data: workspace } = useQuery(workspaceOptions(workspaceId))
  const accountLink = useResourceMutation({
    mutation: siteWorkspacesAccountLinkMutation(),
    // Opening the page changes nothing the app holds.
    invalidate: false,
    errorTitle: t(($) => $.userMenu.accountErrorTitle),
    onDone: ({ url, token }) => {
      const target = new URL(url)
      target.searchParams.set('token', token)
      window.open(target.toString(), '_blank', 'noopener')
    },
  })

  if (!workspace?.accountLinkAvailable) {
    return null
  }
  return (
    <Menu.Item
      leftSection={<IconExternalLink size={16} />}
      onClick={() => accountLink.mutate({ path: { workspaceId } })}
    >
      {t(($) => $.userMenu.account)}
    </Menu.Item>
  )
}

// UserMenu is the header account dropdown: the signed-in User's block (it opens the profile),
// workspace settings, the Account link, logout.
// `workspaceId` is the active workspace (absent in the account layout); the workspace
// items only render when one is set. Logout is useLogout.
export function UserMenu({ workspaceId }: { workspaceId?: string }) {
  const { t } = useTranslation()
  const me = useQuery(siteUserGetMeOptions()).data

  const logoutMutation = useLogout()

  return (
    <Menu position="bottom-end" withinPortal>
      <Menu.Target>
        <UnstyledButton aria-label={t(($) => $.userMenu.menuLabel)}>
          <Group gap="xs" wrap="nowrap">
            <Avatar radius="xl" size={32} color="blue">
              <IconUser size={18} />
            </Avatar>
            <Box visibleFrom="sm" lh={0}>
              <IconChevronDown size={16} />
            </Box>
          </Group>
        </UnstyledButton>
      </Menu.Target>

      <Menu.Dropdown>
        <MenuItemLink leftSection={<IconUser size={16} />} to={profileRoute.to} py="xs">
          {me ? (
            <Group gap="sm" wrap="nowrap">
              <Avatar radius="xl" size={36} color="initials" name={me.name} />
              <div>
                <Text size="sm" fw={500}>
                  {me.name}
                </Text>
                <Text size="xs" c="dimmed">
                  {me.email}
                </Text>
              </div>
            </Group>
          ) : (
            <Group gap="sm" wrap="nowrap">
              <Avatar radius="xl" size={36} color="blue">
                <IconUser size={18} />
              </Avatar>
              <Text size="sm">{t(($) => $.userMenu.profile)}</Text>
            </Group>
          )}
        </MenuItemLink>
        <Menu.Divider />
        {workspaceId ? (
          <MenuItemLink
            to={settingsRoute.to}
            params={{ workspaceId }}
            leftSection={<IconSettings size={16} />}
          >
            {t(($) => $.userMenu.workspaceSettings)}
          </MenuItemLink>
        ) : null}
        {workspaceId ? <AccountLinkItem workspaceId={workspaceId} /> : null}
        <DeletedWorkspacesMenuSection />
        <Menu.Divider />
        <Menu.Item leftSection={<IconLogout size={16} />} onClick={() => logoutMutation.mutate({})}>
          {t(($) => $.userMenu.logout)}
        </Menu.Item>
      </Menu.Dropdown>
    </Menu>
  )
}
