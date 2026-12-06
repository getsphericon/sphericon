import { Group } from '@mantine/core'
import { IconRobot } from '@tabler/icons-react'
import type { ReactNode } from 'react'
import { useTranslation } from 'react-i18next'

import { PageHeader } from '../../components/PageHeader.tsx'
import type { SiteAutomationResource } from '../../generated/site/types.gen.ts'
import { AutomationStatusBadge } from './AutomationStatusBadge.tsx'

export function AutomationHeader({
  automation,
  children,
}: {
  automation: SiteAutomationResource
  children?: ReactNode
}) {
  const { t } = useTranslation()
  return (
    <>
      <PageHeader
        title={automation.name}
        kind={{
          icon: <IconRobot size={14} aria-hidden />,
          label: t(($) => $.pageTitles.automation),
        }}
      >
        {children}
      </PageHeader>
      <Group>
        <AutomationStatusBadge automation={automation} />
      </Group>
    </>
  )
}
