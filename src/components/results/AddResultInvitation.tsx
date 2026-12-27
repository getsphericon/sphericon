import { Stack, Text } from '@mantine/core'
import { useQuery } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'

import { Route as newResultRoute } from '../../routes/workspaces/$workspaceId/settings/_general/results/new.tsx'
import { can } from '../../utils/permissions.ts'
import { workspaceOptions } from '../../utils/workspace.ts'
import { EmptyAddLink } from '../PageHeader.tsx'

// What a report shows in place of Results while the list is empty (ADR 0404): an invitation to add
// the first one, for who may change the list, and nothing for the others.
export function AddResultInvitation({ workspaceId }: { workspaceId: string }) {
  const { t } = useTranslation()
  const { data: workspace } = useQuery(workspaceOptions(workspaceId))
  if (!workspace || !can(workspace, 'results:manage')) {
    return null
  }
  return (
    <Stack align="flex-start" gap="xs">
      <Text size="sm">{t(($) => $.workspaceResults.invitation)}</Text>
      <EmptyAddLink
        label={t(($) => $.settings.results.add)}
        to={newResultRoute.to}
        params={{ workspaceId }}
      />
    </Stack>
  )
}
