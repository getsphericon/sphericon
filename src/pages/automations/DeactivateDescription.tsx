import { Skeleton } from '@mantine/core'
import { useSuspenseQuery } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'

import { QueryBoundary } from '../../components/QueryBoundary.tsx'
import { getSiteEnrollmentsListSuspenseQueryOptions } from '../../generated/site-orval/site-automations/site-automations.ts'
import { activeEnrollmentsCountParams } from '../../utils/listParams.ts'

// What Deactivate does, with the Enrollments it ends now. A count that fails to load leaves the
// same sentence without it, since the person can still decide. It stands in a paragraph of the
// confirmation, so its skeleton is a span.
export function DeactivateDescription(props: { workspaceId: string; automationId: string }) {
  const { t } = useTranslation()
  return (
    <QueryBoundary
      fallback={<Skeleton component="span" display="block" height="3em" />}
      errorTitle={t(($) => $.automations.activeEnrollmentsLoadError)}
      renderError={() => <>{t(($) => $.automations.deactivateDescriptionWithoutCount)}</>}
    >
      <DeactivateDescriptionWithCount {...props} />
    </QueryBoundary>
  )
}

function DeactivateDescriptionWithCount({
  workspaceId,
  automationId,
}: {
  workspaceId: string
  automationId: string
}) {
  const { t } = useTranslation()
  const { totalItems } = useSuspenseQuery(
    getSiteEnrollmentsListSuspenseQueryOptions(
      workspaceId,
      automationId,
      activeEnrollmentsCountParams(),
    ),
  ).data
  return <>{t(($) => $.automations.deactivateDescription, { count: totalItems })}</>
}
