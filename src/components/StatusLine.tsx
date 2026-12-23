import { Box, Group, Text } from '@mantine/core'
import type { ReactNode } from 'react'
import { useTranslation } from 'react-i18next'

import { RelativeTime } from './RelativeTime.tsx'

// The line under a resource page's header (docs/standards/ui.md, "Page header"): its status first,
// then what the resource does now in dimmed words, then when it last changed, so the status never
// stands alone on the line. A resource that no longer changes (a sent Broadcast) leaves out
// `updatedAt`.
export function StatusLine({
  status,
  updatedAt,
  children,
}: {
  status: ReactNode
  updatedAt?: string
  children?: ReactNode
}) {
  const { t } = useTranslation()
  return (
    <Group gap="lg" c="dimmed">
      <Box c="var(--mantine-color-text)">{status}</Box>
      {children}
      {updatedAt === undefined ? null : (
        <Text size="sm">
          {t(($) => $.statusLine.updated)} <RelativeTime value={updatedAt} />
        </Text>
      )}
    </Group>
  )
}

// A value the line names (an event, an action), in the text color so that it stands out of the
// dimmed words around it.
export function StatusLineValue({ children }: { children: ReactNode }) {
  return (
    <Text span size="sm" c="var(--mantine-color-text)" variant="strong">
      {children}
    </Text>
  )
}
