import { Stack } from '@mantine/core'
import { IconArrowLeft, IconShieldLock, IconUser } from '@tabler/icons-react'
import { useTranslation } from 'react-i18next'

import { Icon } from '../components/Icon.tsx'
import { NavLinkLink } from '../components/RouterLink.tsx'
import { Route as profileRoute } from '../routes/account/index.tsx'
import { Route as securityRoute } from '../routes/account/security.tsx'
import { Route as indexRoute } from '../routes/index.tsx'

// AccountNavbar is the sidebar for the workspace-independent account area:
// a way back to the workspace dashboard plus account sections.
export function AccountNavbar() {
  const { t } = useTranslation()

  return (
    <Stack gap={0}>
      <NavLinkLink
        to={indexRoute.to}
        label={t(($) => $.account.backToDashboard)}
        leftSection={<Icon icon={IconArrowLeft} />}
        activeOptions={{ exact: true }}
      />
      <NavLinkLink
        to={profileRoute.to}
        label={t(($) => $.account.profile)}
        leftSection={<Icon icon={IconUser} />}
        activeOptions={{ exact: true }}
      />
      <NavLinkLink
        to={securityRoute.to}
        label={t(($) => $.account.security)}
        leftSection={<Icon icon={IconShieldLock} />}
        activeOptions={{ exact: true }}
      />
    </Stack>
  )
}
