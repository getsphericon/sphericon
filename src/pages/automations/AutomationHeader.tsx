import { Group } from '@mantine/core'
import type { ReactNode } from 'react'

import { PageHeader } from '../../components/PageHeader.tsx'
import { useResourceKind } from '../../components/resourceKind.tsx'
import type { SiteAutomationResource } from '../../generated/site/types.gen.ts'
import { AutomationStateBadge } from './AutomationStateBadge.tsx'

export function AutomationHeader({
  automation,
  children,
  details,
}: {
  automation: SiteAutomationResource
  children?: ReactNode
  // What a page says on the status line, after the status, dimmed (the report: its live version).
  details?: ReactNode
}) {
  const kind = useResourceKind('automation')
  return (
    <>
      <PageHeader title={automation.name} kind={kind}>
        {children}
      </PageHeader>
      <Group gap="lg" c="dimmed">
        <AutomationStateBadge automation={automation} />
        {details}
      </Group>
    </>
  )
}
