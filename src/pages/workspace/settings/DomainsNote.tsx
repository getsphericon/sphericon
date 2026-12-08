import { Group, Text } from '@mantine/core'
import { useTranslation } from 'react-i18next'

import { AnchorLink } from '../../../components/RouterLink.tsx'
import { Route as domainsRoute } from '../../../routes/workspaces/$workspaceId/settings/domains.tsx'

// DomainsNote tells a page whose domain moved to Domains (ADR 0220) where it is now, with a link
// there: Email for the Sending domains, Tracking for the Tracking domain.
export function DomainsNote({ workspaceId, note }: { workspaceId: string; note: string }) {
  const { t } = useTranslation()
  return (
    <Group gap="xs">
      <Text variant="description" size="sm" c="dimmed">
        {note}
      </Text>
      <AnchorLink to={domainsRoute.to} params={{ workspaceId }} size="sm">
        {t(($) => $.settings.domainsNote.open)}
      </AnchorLink>
    </Group>
  )
}
