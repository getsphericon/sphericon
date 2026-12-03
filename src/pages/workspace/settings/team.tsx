import { Stack, Tabs } from '@mantine/core'
import { useDisclosure } from '@mantine/hooks'
import { useTranslation } from 'react-i18next'

import { AddButton } from '../../../components/PageHeader.tsx'
import { Route as teamRoute } from '../../../routes/workspaces/$workspaceId/settings/team.tsx'
import { can } from '../../../utils/permissions.ts'
import { InviteMemberModal, InvitationsSection } from '../InvitationsSection.tsx'
import { JoinDomainsSection } from '../JoinDomainsSection.tsx'
import { MembersSection } from '../MembersSection.tsx'
import { SecondFactorRequirementSection } from '../SecondFactorRequirementSection.tsx'
import { SettingsFrame } from './SettingsFrame.tsx'

export function TeamPage() {
  const { t } = useTranslation()
  const [inviting, { open, close }] = useDisclosure(false)
  const { workspaceId } = teamRoute.useParams()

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
      {(workspace) => (
        <Stack gap="xl">
          {inviting && can(workspace, 'members:manage') ? (
            <InviteMemberModal workspaceId={workspace.id} onClose={close} />
          ) : null}
          <Tabs defaultValue="members" keepMounted={false}>
            <Tabs.List aria-label={t(($) => $.settings.nav.team)}>
              <Tabs.Tab value="members">{t(($) => $.settings.members.title)}</Tabs.Tab>
              <Tabs.Tab value="invitations">
                {t(($) => $.settings.members.invitationsTitle)}
              </Tabs.Tab>
            </Tabs.List>
            <Tabs.Panel value="members" pt="md">
              <MembersSection workspace={workspace} />
            </Tabs.Panel>
            <Tabs.Panel value="invitations" pt="md">
              <InvitationsSection workspace={workspace} />
            </Tabs.Panel>
          </Tabs>
          <SecondFactorRequirementSection workspace={workspace} />
          {can(workspace, 'join_domains:manage') ? (
            <JoinDomainsSection workspaceId={workspace.id} />
          ) : null}
        </Stack>
      )}
    </SettingsFrame>
  )
}
