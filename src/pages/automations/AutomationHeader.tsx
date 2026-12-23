import type { ReactNode } from 'react'
import { useTranslation } from 'react-i18next'

import { PageHeader } from '../../components/PageHeader.tsx'
import { AnchorLink } from '../../components/RouterLink.tsx'
import type { SiteAutomationResource } from '../../generated/site-orval/models.ts'
import { Route as automationsRoute } from '../../routes/workspaces/$workspaceId/automations.tsx'
import { Route as workspaceRoute } from '../../routes/workspaces/$workspaceId/route.tsx'
import { AutomationStatus } from './AutomationStatus.tsx'

// The header of an Automation's builder and report, with its status beside the name
// (docs/standards/ui.md, "Page header"). What the live version does is on the report's own tab.
export function AutomationHeader({
  automation,
  editing = false,
  children,
}: {
  automation: SiteAutomationResource
  // The builder: its title says it is the edit page.
  editing?: boolean
  children?: ReactNode
}) {
  const { t } = useTranslation()
  const { workspaceId } = workspaceRoute.useParams()
  return (
    <PageHeader
      title={editing ? t(($) => $.actions.editNamed, { name: automation.name }) : automation.name}
      description="automations"
      rightSection={<AutomationStatus automation={automation} />}
      trail={
        <AnchorLink to={automationsRoute.to} params={{ workspaceId }}>
          {t(($) => $.nav.automations)}
        </AnchorLink>
      }
    >
      {children}
    </PageHeader>
  )
}
