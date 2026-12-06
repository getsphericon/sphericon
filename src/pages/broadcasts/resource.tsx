import { useSuspenseQuery } from '@tanstack/react-query'
import { Navigate } from '@tanstack/react-router'
import { useTranslation } from 'react-i18next'

import { QueryBoundary } from '../../components/QueryBoundary.tsx'
import { PageSkeleton } from '../../components/Skeletons.tsx'
import { siteBroadcastsGetOptions } from '../../generated/site/@tanstack/react-query.gen.ts'
import { Route as broadcastsEditRoute } from '../../routes/workspaces/$workspaceId/broadcasts/$broadcastId/edit.tsx'
import { broadcastRoutes } from '../../utils/broadcastRoutes.ts'

// Every Channel's Broadcast is edited on pages of its own (ADR 0210). The shared edit path names no
// Channel: a link made before they were opens the Channel's edit page, which sends a Broadcast past
// its draft on to its report.
export function BroadcastEditPage() {
  const { t } = useTranslation()
  const { broadcastId } = broadcastsEditRoute.useParams()
  return (
    <QueryBoundary
      fallback={<PageSkeleton />}
      errorTitle={t(($) => $.alerts.broadcastLoadErrorTitle)}
    >
      <BroadcastEdit key={broadcastId} />
    </QueryBoundary>
  )
}

function BroadcastEdit() {
  const { workspaceId, broadcastId } = broadcastsEditRoute.useParams()
  const { data } = useSuspenseQuery(
    siteBroadcastsGetOptions({ path: { workspaceId, id: broadcastId } }),
  )
  return (
    <Navigate
      to={broadcastRoutes[data.channel].edit}
      params={{ workspaceId, broadcastId }}
      replace
    />
  )
}
