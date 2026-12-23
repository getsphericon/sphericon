import { Menu } from '@mantine/core'
import { IconBook, IconLogout, IconShieldLock, IconUser } from '@tabler/icons-react'
import { useQuery } from '@tanstack/react-query'
import type { ReactNode } from 'react'
import { useTranslation } from 'react-i18next'

import { getSiteUserGetMeQueryOptions } from '../generated/site-orval/site-user/site-user.ts'
import { useLogout } from '../hooks/useLogout.ts'
import { Route as profileRoute } from '../routes/account/index.tsx'
import { Route as securityRoute } from '../routes/account/security.tsx'
import { docsLink } from '../utils/docs.ts'
import { Icon } from './Icon.tsx'
import { IdentityButton } from './IdentityButton.tsx'
import { MenuItemLink } from './RouterLink.tsx'

// UserMenu is the signed-in User's menu, at the foot of the sidebar: what is theirs whatever the
// Workspace (the profile, the security of their sign-in), the documentation, logout. What belongs to
// a Workspace is in WorkspaceMenu. `children` sit above the documentation: the create page, which has
// no WorkspaceMenu, puts the deleted Workspaces there. Logout is useLogout.
export function UserMenu({ children }: { children?: ReactNode }) {
  const { t } = useTranslation()
  const me = useQuery(getSiteUserGetMeQueryOptions()).data
  const logoutMutation = useLogout()

  return (
    <Menu position="top-start" width="target">
      <Menu.Target>
        <IdentityButton
          label={t(($) => $.userMenu.label)}
          name={me?.name ?? ''}
          secondary={me?.email}
        />
      </Menu.Target>
      <Menu.Dropdown>
        <MenuItemLink to={profileRoute.to} leftSection={<Icon icon={IconUser} />}>
          {t(($) => $.account.profile)}
        </MenuItemLink>
        <MenuItemLink to={securityRoute.to} leftSection={<Icon icon={IconShieldLock} />}>
          {t(($) => $.account.security)}
        </MenuItemLink>
        {children}
        <Menu.Divider />
        <Menu.Item
          component="a"
          href={docsLink('docs')}
          target="_blank"
          rel="noreferrer"
          leftSection={<Icon icon={IconBook} />}
        >
          {t(($) => $.nav.docs)}
        </Menu.Item>
        <Menu.Item leftSection={<Icon icon={IconLogout} />} onClick={() => logoutMutation.mutate()}>
          {t(($) => $.userMenu.logout)}
        </Menu.Item>
      </Menu.Dropdown>
    </Menu>
  )
}
