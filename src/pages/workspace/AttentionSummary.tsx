import { Alert, Group, Text } from '@mantine/core'
import { IconAlertTriangle } from '@tabler/icons-react'
import { useTranslation } from 'react-i18next'

import { QueryBoundary } from '../../components/QueryBoundary.tsx'
import { AnchorLink } from '../../components/RouterLink.tsx'
import { useAttentionRows } from '../../hooks/useAttentionRows.ts'
import { Route as attentionRoute } from '../../routes/workspaces/$workspaceId/attention.tsx'

// AttentionAlert is how many rows Needs attention holds, with a link to its page, and nothing while
// it holds none: the overview has no "all good" box (ADR 0073).
function AttentionAlert({ workspaceId }: { workspaceId: string }) {
  const { t } = useTranslation()
  const count = useAttentionRows(workspaceId).length
  if (count === 0) {
    return null
  }
  return (
    <Alert
      color="yellow"
      variant="outline"
      icon={<IconAlertTriangle size={18} aria-hidden />}
      py="sm"
    >
      <Group justify="space-between" wrap="nowrap">
        <Text size="sm">{t(($) => $.overview.attention, { count })}</Text>
        <AnchorLink to={attentionRoute.to} params={{ workspaceId }} size="sm" fw={500}>
          {t(($) => $.overview.attentionReview)}
        </AnchorLink>
      </Group>
    </Alert>
  )
}

// AttentionSummary is the overview's first block: a yellow outline alert, the same whatever the
// severity, with one sentence that counts the rows and names no item, and a link to Needs
// attention (ADR 0214, amending 0209). It shows nothing while it loads, since most of the time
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
      <AttentionAlert workspaceId={workspaceId} />
    </QueryBoundary>
  )
}
