import { Stack, Tabs } from '@mantine/core'
import { useDisclosure } from '@mantine/hooks'
import { useTranslation } from 'react-i18next'

import { AddButton } from '../../../components/PageHeader.tsx'
import {
  Route as teamRoute,
  TEAM_TABS,
} from '../../../routes/workspaces/$workspaceId/settings/team.tsx'
import { can } from '../../../utils/permissions.ts'
import { InviteMemberModal, InvitationsSection } from '../InvitationsSection.tsx'
import { JoinDomainsSection } from '../JoinDomainsSection.tsx'
import { JoinLinkSection } from '../JoinLinkSection.tsx'
import { MembersSection } from '../MembersSection.tsx'
import { SettingsFrame } from './SettingsFrame.tsx'

export function TeamPage() {
  const { t } = useTranslation()
  const [inviting, { open, close }] = useDisclosure(false)
  const { workspaceId } = teamRoute.useParams()
  const { tab } = teamRoute.useSearch()
  const navigate = teamRoute.useNavigate()

  return (
    <SettingsFrame
      workspaceId={workspaceId}
      title={t(($) => $.settings.nav.team)}
      renderAdd={(workspace) =>
        can(workspace, 'members:manage') ? (
          <AddButton label={t(($) => $.settings.members.add)} onClick={open} />
        ) : null
      }
    >
      {(workspace) => {
        // Access holds the ways in that need no personal invitation; who manages none sees no tab.
        const showsAccess =
          can(workspace, 'members:manage') || can(workspace, 'join_domains:manage')
        const openTab = tab === 'access' && !showsAccess ? 'members' : tab
        return (
          <>
            {inviting && can(workspace, 'members:manage') ? (
              <InviteMemberModal workspaceId={workspace.id} onClose={close} />
            ) : null}
            <Tabs
              value={openTab}
              onChange={(next) => {
                const nextTab = TEAM_TABS.find((value) => value === next)
                if (nextTab) {
                  void navigate({ search: { tab: nextTab } })
                }
              }}
              keepMounted={false}
            >
              <Tabs.List aria-label={t(($) => $.settings.nav.team)}>
                <Tabs.Tab value="members">{t(($) => $.settings.members.title)}</Tabs.Tab>
                <Tabs.Tab value="invitations">
                  {t(($) => $.settings.members.invitationsTitle)}
                </Tabs.Tab>
                {showsAccess ? (
                  <Tabs.Tab value="access">{t(($) => $.settings.members.accessTitle)}</Tabs.Tab>
                ) : null}
              </Tabs.List>
              <Tabs.Panel value="members" pt="md">
                <MembersSection workspace={workspace} />
              </Tabs.Panel>
              <Tabs.Panel value="invitations" pt="md">
                <InvitationsSection workspace={workspace} />
              </Tabs.Panel>
              {showsAccess ? (
                <Tabs.Panel value="access" pt="md">
                  <Stack gap="xl">
                    {can(workspace, 'members:manage') ? (
                      <JoinLinkSection workspaceId={workspace.id} />
                    ) : null}
                    {can(workspace, 'join_domains:manage') ? (
                      <JoinDomainsSection workspaceId={workspace.id} />
                    ) : null}
                  </Stack>
                </Tabs.Panel>
              ) : null}
            </Tabs>
          </>
        )
      }}
    </SettingsFrame>
  )
}
