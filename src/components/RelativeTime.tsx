import { Text, Tooltip } from '@mantine/core'

import { useFormat } from '../hooks/useFormat.ts'

// RelativeTime shows a moment as "5 minutes ago", with the exact date and time on hover. For
// feeds, where how recent a row is matters more than its timestamp. The exact time is in the User
// time zone (ADR 0068), which it names.
export function RelativeTime({ value }: { value: string }) {
  const { formatRelative, formatZonedDateTime } = useFormat()
  return (
    <Tooltip label={formatZonedDateTime(value)}>
      <Text span inherit>
        <time dateTime={value}>{formatRelative(value)}</time>
      </Text>
    </Tooltip>
  )
}
