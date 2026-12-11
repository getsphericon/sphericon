import { Card, Group, Text } from '@mantine/core'
import { useId } from 'react'
import type { ReactNode } from 'react'

import { Change } from './Change.tsx'

// A key figure of a report as a card: the figure large, its change from the period before in the
// corner while there is one, and what it is of under it (`children`). The card is an article named
// by its label, so figures that read alike on two cards are told apart.
export function HeadlineCard({
  label,
  value,
  change = null,
  adverse = false,
  children,
}: {
  label: string
  value: ReactNode
  change?: string | null
  adverse?: boolean
  children: ReactNode
}) {
  const labelId = useId()
  return (
    <Card component="article" withBorder padding="md" aria-labelledby={labelId}>
      <Group justify="space-between" gap="xs" wrap="nowrap">
        <Text id={labelId} size="sm" c="dimmed">
          {label}
        </Text>
        <Change change={change} adverse={adverse} />
      </Group>
      <Text component="div" fz="h1" fw={700} lh={1.2}>
        {value}
      </Text>
      {children}
    </Card>
  )
}
