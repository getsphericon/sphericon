import { Group } from '@mantine/core'
import type { ReactNode } from 'react'

import { PageHeader } from '../../components/PageHeader.tsx'
import { useResourceKind } from '../../components/resourceKind.tsx'
import type { SiteAutomationResource } from '../../generated/site/types.gen.ts'
import { AutomationStatusBadge } from './AutomationStatusBadge.tsx'

export function AutomationHeader({
  automation,
  children,
}: {
  automation: SiteAutomationResource
  children?: ReactNode
}) {
  const kind = useResourceKind('automation')
  return (
    <>
      <PageHeader title={automation.name} kind={kind}>
        {children}
      </PageHeader>
      <Group>
        <AutomationStatusBadge automation={automation} />
      </Group>
    </>
  )
}
