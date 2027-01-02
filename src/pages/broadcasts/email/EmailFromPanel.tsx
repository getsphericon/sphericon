import { Accordion, Group, Stack } from '@mantine/core'
import type { ReactNode } from 'react'
import { useTranslation } from 'react-i18next'

import { DomainChoicePaging, FromDomainHints } from './FromAddressInputs.tsx'
import type { useEmailFrom } from './useEmailFrom.ts'

// The From row's panel of an email (useEmailFrom): its Integration, then what may be written over the
// Integration's own From. The fields are the form's, so a Broadcast and a series each render theirs.
export function EmailFromPanel({
  workspaceId,
  verification,
  integration,
  names,
  address,
}: {
  workspaceId: string
  verification: ReturnType<typeof useEmailFrom>['verification']
  integration: ReactNode
  names: ReactNode
  address: ReactNode
}) {
  const { t } = useTranslation()
  return (
    <Stack gap="sm">
      {integration}
      <FromDomainHints workspaceId={workspaceId} verification={verification} />
      <Accordion variant="contained" keepMounted keepMountedMode="display-none">
        <Accordion.Item value="override">
          <Accordion.Control>{t(($) => $.broadcasts.fromOverride)}</Accordion.Control>
          <Accordion.Panel>
            <Stack gap="xs">
              <Group grow align="flex-start">
                <Stack gap="xs">{names}</Stack>
                {address}
              </Group>
              <DomainChoicePaging domains={verification.domains} />
            </Stack>
          </Accordion.Panel>
        </Accordion.Item>
      </Accordion>
    </Stack>
  )
}
