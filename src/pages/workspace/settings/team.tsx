import { Stack, Tabs } from '@mantine/core'
import { useTranslation } from 'react-i18next'

import { Route as teamRoute } from '../../../routes/workspaces/$workspaceId/settings/team.tsx'
import { can } from '../../../utils/permissions.ts'
import { InvitationsSection } from '../InvitationsSection.tsx'
import { JoinDomainsSection } from '../JoinDomainsSection.tsx'
import { MembersSection } from '../MembersSection.tsx'
import { SecondFactorRequirementSection } from '../SecondFactorRequirementSection.tsx'
import { SettingsFrame } from './SettingsFrame.tsx'

export function TeamPage() {
  const { t } = useTranslation()
  const { workspaceId } = teamRoute.useParams()

  return (
    <SettingsFrame workspaceId={workspaceId} title={t(($) => $.settings.nav.team)}>
      {(workspace) => (
        <Stack gap="xl">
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
