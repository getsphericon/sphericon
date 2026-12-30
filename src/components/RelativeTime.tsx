import { Text, Tooltip } from '@mantine/core'
import { useSyncExternalStore } from 'react'

import { useFormat } from '../hooks/useFormat.ts'

const TICK_MS = 10_000

function onTick(changed: () => void) {
  const timer = setInterval(changed, TICK_MS)
  return () => clearInterval(timer)
}

const never = () => () => undefined

// RelativeTime shows a moment as "5 minutes ago", with the exact date and time on hover. For
// feeds, where how recent a row is matters more than its timestamp. The exact time is in the User
// time zone (ADR 0068), which it names. With `ticking` it stays right on a page left open, for one that
// follows what happens; the others are as old as the page.
export function RelativeTime({ value, ticking = false }: { value: string; ticking?: boolean }) {
  const { formatRelative, formatZonedDateTime } = useFormat()
  const text = useSyncExternalStore(ticking ? onTick : never, () => formatRelative(value))
  return (
    <Tooltip label={formatZonedDateTime(value)}>
      <Text span inherit>
        <time dateTime={value}>{text}</time>
      </Text>
    </Tooltip>
  )
}
