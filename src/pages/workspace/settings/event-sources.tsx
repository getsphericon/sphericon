import { Stack } from '@mantine/core'
import { useTranslation } from 'react-i18next'

import { Route as sourcesRoute } from '../../../routes/workspaces/$workspaceId/settings/tracking/sources.tsx'
import { can } from '../../../utils/permissions.ts'
import { EventSourcesSection } from './EventSourcesSection.tsx'
import { SendEvents } from './SendEvents.tsx'
import { SettingsFrame } from './SettingsFrame.tsx'

// EventSourcesPage is where events come from past the site tracker: the customer data platforms an
// Owner or Admin connects (ADR 0236), offered only with event_sources:manage as the API refuses
// everyone else, and the SDKs for the customer's own code, which every member sees.
export function EventSourcesPage() {
  const { t } = useTranslation()
  const { workspaceId } = sourcesRoute.useParams()

  return (
    <SettingsFrame workspaceId={workspaceId} title={t(($) => $.settings.nav.trackingSources)}>
      {(workspace) => (
        <Stack gap="xl">
          {can(workspace, 'event_sources:manage') && (
            <EventSourcesSection workspaceId={workspace.id} />
          )}
          <SendEvents />
        </Stack>
      )}
    </SettingsFrame>
  )
}
