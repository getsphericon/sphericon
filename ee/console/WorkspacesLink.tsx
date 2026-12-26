import { useTranslation } from 'react-i18next'

import { Icon } from '#core/components/Icon.tsx'
import { NavLinkLink } from '#core/components/RouterLink.tsx'
import { resourceIcons } from '#core/utils/resourceIcons.ts'

import { Route as consoleWorkspacesRoute } from './routes/console/_authed/_enterprise/workspaces.index.tsx'

// The Workspaces in the console's menu.
export function WorkspacesLink() {
  const { t } = useTranslation('edition')
  return (
    <NavLinkLink
      to={consoleWorkspacesRoute.to}
      label={t(($) => $.nav.workspaces)}
      leftSection={<Icon icon={resourceIcons.workspace} />}
    />
  )
}
