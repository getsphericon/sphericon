import { Avatar, Box, Group, Menu, Persona, UnstyledButton } from '@mantine/core'
import {
  IconChevronDown,
  IconExternalLink,
  IconLogout,
  IconSettings,
  IconUser,
} from '@tabler/icons-react'
import { useQuery } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'

import { getSiteUserGetMeQueryOptions } from '../generated/site-orval/site-user/site-user.ts'
import { useSiteWorkspacesCreateAccountLinkToken } from '../generated/site-orval/site-workspaces/site-workspaces.ts'
import { useLogout } from '../hooks/useLogout.ts'
import { useMutationFeedback } from '../hooks/useMutationFeedback.ts'
import { Route as profileRoute } from '../routes/account/index.tsx'
import { Route as settingsRoute } from '../routes/workspaces/$workspaceId/settings/index.tsx'
import { workspaceOptions } from '../utils/workspace.ts'
import { DeletedWorkspacesMenuSection } from './DeletedWorkspacesMenuSection.tsx'
import { Icon } from './Icon.tsx'
import { MenuItemLink } from './RouterLink.tsx'

// The Account link of a Workspace that offers one (`accountLinkAvailable`): the server mints a
// short-lived token and names the page; the app only opens it.
function AccountLinkItem({ workspaceId }: { workspaceId: string }) {
  const actionFeedback = useMutationFeedback()

  const { t } = useTranslation()
  const { data: workspace } = useQuery(workspaceOptions(workspaceId))
  const accountLink = useSiteWorkspacesCreateAccountLinkToken({
    mutation: {
      meta: { invalidates: false },
      onSuccess: ({ url, token }) => {
        const target = new URL(url)
        target.searchParams.set('token', token)
        window.open(target.toString(), '_blank', 'noopener')
      },
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.userMenu.accountErrorTitle),
        ),
    },
  })

  if (!workspace?.accountLinkAvailable) {
    return null
  }
  return (
    <Menu.Item
      leftSection={<Icon icon={IconExternalLink} />}
      onClick={() => accountLink.mutate({ workspaceId })}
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
  const me = useQuery(getSiteUserGetMeQueryOptions()).data

  const logoutMutation = useLogout()

  return (
    <Menu position="bottom-end">
      <Menu.Target>
        <UnstyledButton aria-label={t(($) => $.userMenu.menuLabel)}>
          <Group gap="xs" wrap="nowrap">
            <Avatar color="blue">
              <Icon icon={IconUser} />
            </Avatar>
            <Box visibleFrom="sm" lh={0}>
              <Icon icon={IconChevronDown} />
            </Box>
          </Group>
        </UnstyledButton>
      </Menu.Target>

      <Menu.Dropdown>
        <MenuItemLink to={profileRoute.to} py="xs">
          {me ? (
            <Persona size="sm" name={me.name} secondaryText={me.email} />
          ) : (
            <Persona
              size="sm"
              name={t(($) => $.userMenu.profile)}
              avatar={{ color: 'blue', children: <Icon icon={IconUser} /> }}
            />
          )}
        </MenuItemLink>
        {workspaceId ? (
          <>
            <Menu.Divider />
            <MenuItemLink
              to={settingsRoute.to}
              params={{ workspaceId }}
              leftSection={<Icon icon={IconSettings} />}
            >
              {t(($) => $.userMenu.workspaceSettings)}
            </MenuItemLink>
            <AccountLinkItem workspaceId={workspaceId} />
          </>
        ) : null}
        <DeletedWorkspacesMenuSection />
        <Menu.Divider />
        <Menu.Item leftSection={<Icon icon={IconLogout} />} onClick={() => logoutMutation.mutate()}>
          {t(($) => $.userMenu.logout)}
        </Menu.Item>
      </Menu.Dropdown>
    </Menu>
  )
}
