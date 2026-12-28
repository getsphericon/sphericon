import { Alert, Stack, Text } from '@mantine/core'
import { IconPlayerPause } from '@tabler/icons-react'
import { useQuery } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'

import { HoldActionLink } from '../components/HoldActionLink.tsx'
import { Icon } from '../components/Icon.tsx'
import { getSiteOrganizationsListHoldsQueryOptions } from '../generated/site-orval/site-organizations/site-organizations.ts'

// OrganizationHoldBanner tells a person with a role in the Organization that all its Workspaces are
// held (ADR 0411): each setter's message as given, with its link.
export function OrganizationHoldBanner({ organizationId }: { organizationId: string }) {
  const { t } = useTranslation()
  const holds = useQuery(getSiteOrganizationsListHoldsQueryOptions(organizationId)).data ?? []
  if (holds.length === 0) {
    return null
  }
  return (
    <Alert
      color="yellow"
      icon={<Icon icon={IconPlayerPause} />}
      title={t(($) => $.workspaceHold.title)}
      mb="md"
    >
      <Stack>
        {holds.map((hold) => (
          <Stack key={hold.id} gap="xs" align="flex-start">
            <Text size="sm">{hold.message}</Text>
            {hold.actionUrl ? <HoldActionLink actionUrl={hold.actionUrl} /> : null}
          </Stack>
        ))}
      </Stack>
    </Alert>
  )
}
