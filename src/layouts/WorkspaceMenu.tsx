import { Menu, ScrollArea, Text } from '@mantine/core'
import { IconCheck, IconExternalLink, IconPlus, IconUsers } from '@tabler/icons-react'
import { useNavigate } from '@tanstack/react-router'
import { capitalize } from 'es-toolkit'
import { useTranslation } from 'react-i18next'

import { DeletedWorkspacesMenuSection } from '../components/DeletedWorkspacesMenuSection.tsx'
import { Icon } from '../components/Icon.tsx'
import { IdentityButton } from '../components/IdentityButton.tsx'
import { MenuItemLink } from '../components/RouterLink.tsx'
import type { SiteWorkspaceResource } from '../generated/site-orval/models.ts'
import { useSiteWorkspacesCreateAccountLinkToken } from '../generated/site-orval/site-workspaces/site-workspaces.ts'
import { useMutationFeedback } from '../hooks/useMutationFeedback.ts'
import { useRoleLabels } from '../hooks/useRoleLabels.ts'
import { Route as overviewRoute } from '../routes/workspaces/$workspaceId/index.tsx'
import { Route as teamRoute } from '../routes/workspaces/$workspaceId/settings/team.tsx'
import { Route as newWorkspaceRoute } from '../routes/workspaces/new.tsx'

const MENU_WIDTH = 280
// About seven Workspaces: a longer list scrolls, and what follows it stays in sight.
const LIST_HEIGHT = 250

// The Account link of a Workspace that offers one (`accountLinkAvailable`): the server mints a
// short-lived token and names the page; the app only opens it.
function AccountLinkItem({ workspaceId }: { workspaceId: string }) {
  const actionFeedback = useMutationFeedback()

  const { t } = useTranslation()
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
          t(($) => $.workspaceMenu.accountErrorTitle),
        ),
    },
  })

  return (
    <Menu.Item
      leftSection={<Icon icon={IconExternalLink} />}
      onClick={() => accountLink.mutate({ workspaceId })}
    >
      {t(($) => $.workspaceMenu.account)}
    </Menu.Item>
  )
}

// WorkspaceMenu says at the top of the sidebar which Workspace its pages are of, and holds what is
// about Workspaces (ADR 0352): switching to another one, whose overview opens, creating one,
// restoring a deleted one, and the current one's team and Account link. Each option shows the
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
        <Menu.Label>{t(($) => $.workspaceMenu.workspaces)}</Menu.Label>
        <ScrollArea.Autosize mah={LIST_HEIGHT}>
          <Menu.RadioGroup
            value={workspaceId}
            onChange={(id) => void navigate({ to: overviewRoute.to, params: { workspaceId: id } })}
          >
            {workspaces.map((workspace) => (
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
        {current?.accountLinkAvailable ? <AccountLinkItem workspaceId={workspaceId} /> : null}
      </Menu.Dropdown>
    </Menu>
  )
}
