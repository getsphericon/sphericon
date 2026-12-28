import { Fieldset, Menu, ScrollArea, Text } from '@mantine/core'
import { IconCheck, IconPlus, IconUsers } from '@tabler/icons-react'
import { useNavigate } from '@tanstack/react-router'
import { capitalize, groupBy } from 'es-toolkit'
import { useTranslation } from 'react-i18next'

import { DeletedWorkspacesMenuSection } from '../components/DeletedWorkspacesMenuSection.tsx'
import { Icon } from '../components/Icon.tsx'
import { IdentityButton } from '../components/IdentityButton.tsx'
import { OrganizationMenuItems } from '../components/OrganizationMenuItems.tsx'
import { MenuItemLink } from '../components/RouterLink.tsx'
import type { SiteWorkspaceResource } from '../generated/site-orval/models.ts'
import { useRoleLabels } from '../hooks/useRoleLabels.ts'
import { Route as overviewRoute } from '../routes/workspaces/$workspaceId/index.tsx'
import { Route as teamRoute } from '../routes/workspaces/$workspaceId/settings/team.tsx'
import { Route as newWorkspaceRoute } from '../routes/workspaces/new.tsx'

const MENU_WIDTH = 280
// About seven Workspaces: a longer list scrolls, and what follows it stays in sight.
const LIST_HEIGHT = 250

// The Workspaces under their Organizations (ADR 0411), both in the order of the list, which is the
// oldest Workspace first. One not yet placed in an Organization is listed on its own. The prefix of
// the key keeps the groups in that order: an object lists keys that read as numbers by their value.
function byOrganization(workspaces: SiteWorkspaceResource[]) {
  return Object.values(
    groupBy(workspaces, (workspace) => `_${workspace.organization?.id ?? ''}`),
  ).map((members) => ({ organization: members[0]?.organization ?? null, members }))
}

// WorkspaceMenu says at the top of the sidebar which Workspace its pages are of, and holds what is
// about Workspaces (ADR 0352): switching to another one, under the name of its
// Organization, whose overview opens, creating one,
// restoring a deleted one, the current one's team, and the pages of the
// Organizations the User has a role in. Each option shows the
// Workspace's id beside its name, to tell same-named ones apart and to match the id in the URL.
export function WorkspaceMenu({
  workspaceId,
  workspaces,
}: {
  workspaceId: string
  workspaces: SiteWorkspaceResource[]
}) {
  const navigate = useNavigate()
  const { t } = useTranslation()
  const roleLabels = useRoleLabels()
  const current = workspaces.find((w) => w.id === workspaceId)

  return (
    <Menu position="bottom-start" width={MENU_WIDTH}>
      <Menu.Target>
        <IdentityButton
          label={t(($) => $.workspaceMenu.label)}
          name={current?.name ?? ''}
          secondary={current === undefined ? '' : capitalize(roleLabels[current.role])}
          radius="sm"
        />
      </Menu.Target>
      <Menu.Dropdown>
        <ScrollArea.Autosize mah={LIST_HEIGHT}>
          <Menu.RadioGroup
            value={workspaceId}
            onChange={(id) => void navigate({ to: overviewRoute.to, params: { workspaceId: id } })}
          >
            {byOrganization(workspaces).map(({ organization, members }) => {
              const name = organization?.name ?? t(($) => $.workspaceMenu.workspaces)
              return (
                // Mantine's RadioGroup renders no element, so this is what names the group.
                <Fieldset key={organization?.id ?? ''} variant="unstyled" aria-label={name}>
                  <Menu.Label>{name}</Menu.Label>
                  {members.map((workspace) => (
                    <Menu.RadioItem
                      key={workspace.id}
                      value={workspace.id}
                      closeMenuOnClick
                      checkIcon={<Icon icon={IconCheck} />}
                      rightSection={
                        <Text size="xs" c="dimmed">
                          {t(($) => $.workspaceMenu.id, { id: workspace.id })}
                        </Text>
                      }
                    >
                      {workspace.name}
                    </Menu.RadioItem>
                  ))}
                </Fieldset>
              )
            })}
          </Menu.RadioGroup>
        </ScrollArea.Autosize>
        <MenuItemLink to={newWorkspaceRoute.to} leftSection={<Icon icon={IconPlus} />}>
          {t(($) => $.createWorkspace.switcherLabel)}
        </MenuItemLink>
        <DeletedWorkspacesMenuSection />
        <Menu.Divider />
        <MenuItemLink
          to={teamRoute.to}
          params={{ workspaceId }}
          leftSection={<Icon icon={IconUsers} />}
        >
          {t(($) => $.settings.nav.team)}
        </MenuItemLink>
        <OrganizationMenuItems />
      </Menu.Dropdown>
    </Menu>
  )
}
