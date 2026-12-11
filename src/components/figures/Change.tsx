import { Text } from '@mantine/core'

// A change from the period before as quiet text, not a badge: green while it is good, red while it
// is bad (`adverse` turns a rise bad), dimmed while it is none or has no direction (`neutral`).
export function Change({
  change,
  adverse = false,
  neutral = false,
}: {
  change: string | null
  adverse?: boolean
  neutral?: boolean
}) {
  if (change === null) {
    return null
  }
  const rose = change.startsWith('+')
  const flat = neutral || !/[1-9]/.test(change)
  const good = adverse ? !rose : rose
  let color = good ? 'teal.7' : 'red.7'
  if (flat) {
    color = 'dimmed'
  }
  return (
    <Text component="span" size="sm" fw={500} c={color}>
      {change}
    </Text>
  )
}
