// PROTOTYPE, throwaway: four redesigns of the Workspace overview beside today's page, picked by the
// `variant` search param and the floating switcher. Read-only; the per-Channel figures are a stub.
import { Box } from '@mantine/core'
import { useNavigate } from '@tanstack/react-router'
import type { ReactNode } from 'react'

import { PrototypeSwitcher } from '../../../components/PrototypeSwitcher.tsx'
import { Route as overviewRoute } from '../../../routes/workspaces/$workspaceId/index.tsx'
import { VariantBriefing } from './VariantBriefing.tsx'
import { VariantCalendar } from './VariantCalendar.tsx'
import { VariantChannelTable } from './VariantChannelTable.tsx'
import { VariantNowAndPeriod } from './VariantNowAndPeriod.tsx'

const VARIANTS = [
  { key: 'current', name: 'Today’s page' },
  { key: 'A', name: 'Sends as one table' },
  { key: 'A2', name: 'Sends in tabs' },
  { key: 'A3', name: 'Sends as tiles + feed' },
  { key: 'B', name: 'Now | Period, two columns' },
  { key: 'C', name: 'Calendar of sends' },
  { key: 'D', name: 'Briefing, text first' },
] as const

export function OverviewPrototype({ current }: { current: ReactNode }) {
  const { workspaceId } = overviewRoute.useParams()
  const { range, variant } = overviewRoute.useSearch()
  const navigate = useNavigate({ from: overviewRoute.fullPath })
  const props = { workspaceId, range }
  return (
    <Box pb={80}>
      {variant === 'current' && current}
      {variant === 'A' && <VariantChannelTable {...props} sends="table" />}
      {variant === 'A2' && <VariantChannelTable {...props} sends="tabs" />}
      {variant === 'A3' && <VariantChannelTable {...props} sends="tiles" />}
      {variant === 'B' && <VariantNowAndPeriod {...props} />}
      {variant === 'C' && <VariantCalendar {...props} />}
      {variant === 'D' && <VariantBriefing {...props} />}
      {import.meta.env.DEV && (
        <PrototypeSwitcher
          variants={VARIANTS}
          current={variant}
          note={variant === 'current' ? undefined : 'per-Channel figures: stub'}
          onChange={(key) =>
            void navigate({ search: (prev) => ({ ...prev, variant: key }), replace: true })
          }
        />
      )}
    </Box>
  )
}
