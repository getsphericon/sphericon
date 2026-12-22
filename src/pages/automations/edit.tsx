import { useSuspenseQueries } from '@tanstack/react-query'
import { Navigate } from '@tanstack/react-router'
import { useTranslation } from 'react-i18next'

import { QueryBoundary } from '../../components/QueryBoundary.tsx'
import { PageSkeleton } from '../../components/Skeletons.tsx'
import { getSiteAutomationsGetSuspenseQueryOptions } from '../../generated/site-orval/site-automations/site-automations.ts'
import { getSiteBrandKitGetSuspenseQueryOptions } from '../../generated/site-orval/site-brand-kit/site-brand-kit.ts'
import { Route as automationsEditRoute } from '../../routes/workspaces/$workspaceId/automations_/$automationId/edit.tsx'
import { Route as automationsReportRoute } from '../../routes/workspaces/$workspaceId/automations_/$automationId/report.tsx'
import { brandStyle } from '../../utils/messageStyle.ts'
import { AutomationBuilder } from './AutomationBuilder.tsx'

export function AutomationEditPage() {
  const { t } = useTranslation()
  return (
    <QueryBoundary
      fallback={<PageSkeleton />}
      errorTitle={t(($) => $.alerts.automationLoadErrorTitle)}
    >
      <AutomationEdit />
    </QueryBoundary>
  )
}

function AutomationEdit() {
  const { workspaceId, automationId } = automationsEditRoute.useParams()

  // The Brand kit gives a new email step its style (ADR 0218), as it does a new Template.
  const [{ data: automation }, { data: kit }] = useSuspenseQueries({
    queries: [
      getSiteAutomationsGetSuspenseQueryOptions(workspaceId, automationId),
      getSiteBrandKitGetSuspenseQueryOptions(workspaceId),
    ],
  })

  // An archived Automation is read-only until it is unarchived (ADR 0100): its page, which offers
  // no Edit, stands in for the builder.
  if (automation.archivedAt) {
    return (
      <Navigate to={automationsReportRoute.to} params={{ workspaceId, automationId }} replace />
    )
  }

  return (
    <AutomationBuilder
      key={`${workspaceId}:${automation.id}`}
      workspaceId={workspaceId}
      automation={automation}
      brandStyle={brandStyle(kit)}
      brandFooter={kit.footer}
    />
  )
}
