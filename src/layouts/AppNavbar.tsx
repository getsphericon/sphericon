import { NavLink, Stack } from '@mantine/core'
import { IconSettings } from '@tabler/icons-react'
import { useMatchRoute } from '@tanstack/react-router'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'

import { Icon } from '../components/Icon.tsx'
import { Route as settingsRoute } from '../routes/workspaces/$workspaceId/settings/_general/index.tsx'
import { AttentionNavLink } from './AttentionNavLink.tsx'
import { useWorkspaceNavigation } from './workspaceNavigation.tsx'
import type { WorkspaceNavGroup } from './workspaceNavigation.tsx'
import { WorkspaceNavLink } from './WorkspaceNavLink.tsx'

// A group of the sidebar: closed by default and open when one of its pages is being viewed.
// `search` rides along on every page of the group. The navigation stays mounted from page to page,
// so the group opens whenever the route enters it (a link outside the navigation leads there too),
// and the person may close it again; closed, it is marked active while one of its pages is viewed.
function NavGroup({
  workspaceId,
  group: { label, icon, pages, search },
}: {
  workspaceId: string
  group: WorkspaceNavGroup
}) {
  const matchRoute = useMatchRoute()
  const viewing = pages.some(({ route }) =>
    Boolean(matchRoute({ to: route.to, params: { workspaceId }, fuzzy: true })),
  )
  const [opened, setOpened] = useState(viewing)
  // Derived during render, the documented alternative to setState in an effect.
  const [wasViewing, setWasViewing] = useState(viewing)
  if (viewing !== wasViewing) {
    setWasViewing(viewing)
    if (viewing) {
      setOpened(true)
    }
  }
  return (
    <NavLink
      component="button"
      label={label}
      leftSection={icon}
      opened={opened}
      onChange={setOpened}
      active={viewing && !opened}
    >
      {pages.map((page) => (
        <WorkspaceNavLink
          key={page.route.to}
          workspaceId={workspaceId}
          page={page}
          search={search}
        />
      ))}
    </NavLink>
  )
}

// AppNavbar renders the workspace-scoped sidebar: one link per section, active on the
// section's route or anything under it (the overview only on itself). What needs attention and the
// settings are the Workspace's too, so they end its navigation (ADR 0352).
export function AppNavbar({ workspaceId }: { workspaceId: string }) {
  const { t } = useTranslation()
  const entries = useWorkspaceNavigation()
  return (
    <Stack gap={0}>
      {entries.map((entry) =>
        'page' in entry ? (
          <WorkspaceNavLink key={entry.page.route.to} workspaceId={workspaceId} page={entry.page} />
        ) : (
          <NavGroup key={entry.group.label} workspaceId={workspaceId} group={entry.group} />
        ),
      )}
      <AttentionNavLink workspaceId={workspaceId} />
      <WorkspaceNavLink
        workspaceId={workspaceId}
        page={{
          route: settingsRoute,
          label: t(($) => $.nav.settings),
          icon: <Icon icon={IconSettings} />,
        }}
      />
    </Stack>
  )
}
