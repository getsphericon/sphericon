import { Card, Group, Stat } from '@mantine/core'
import { useId } from 'react'
import type { ReactNode } from 'react'

import type { Change } from '../../utils/change.ts'
import { ChangeDiff } from './ChangeDiff.tsx'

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
  change?: Change | null
  adverse?: boolean
  children: ReactNode
}) {
  const labelId = useId()
  return (
    <Card component="article" withBorder padding="md" aria-labelledby={labelId}>
      <Stat>
        <Group justify="space-between" gap="xs" wrap="nowrap">
          <Stat.Label id={labelId}>{label}</Stat.Label>
          <ChangeDiff change={change} adverse={adverse} />
        </Group>
        <Stat.Value fz="h1">
          <div>{value}</div>
        </Stat.Value>
        {children}
      </Stat>
    </Card>
  )
}
