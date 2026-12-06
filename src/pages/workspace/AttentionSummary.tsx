import { Text } from '@mantine/core'
import { useTranslation } from 'react-i18next'

import { QueryBoundary } from '../../components/QueryBoundary.tsx'
import { AnchorLink } from '../../components/RouterLink.tsx'
import { useAttentionRows } from '../../hooks/useAttentionRows.ts'
import { Route as attentionRoute } from '../../routes/workspaces/$workspaceId/attention.tsx'

// AttentionCount is how many rows Needs attention holds, as a link to its page, and nothing while
// it holds none: the overview has no "all good" box (ADR 0073).
function AttentionCount({ workspaceId }: { workspaceId: string }) {
  const { t } = useTranslation()
  const count = useAttentionRows(workspaceId).length
  if (count === 0) {
    return null
  }
  return (
    <Text size="sm">
      <AnchorLink to={attentionRoute.to} params={{ workspaceId }}>
        {t(($) => $.overview.attention, { count })}
      </AnchorLink>
    </Text>
  )
}

// AttentionSummary is the overview's first line: one neutral sentence that points to Needs
// attention, naming no item (ADR 0209). It shows nothing while it loads, since most of the time
// nothing needs attention, and nothing when the read fails: the page says so, and the overview is
// not the place to explain it.
export function AttentionSummary({ workspaceId }: { workspaceId: string }) {
  const { t } = useTranslation()
  return (
    <QueryBoundary
      fallback={null}
      errorTitle={t(($) => $.attention.loadError)}
      renderError={() => null}
    >
      <AttentionCount workspaceId={workspaceId} />
    </QueryBoundary>
  )
}
