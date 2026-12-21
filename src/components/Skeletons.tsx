import { Skeleton, Stack } from '@mantine/core'
import { range } from 'es-toolkit'

// The loading state of a whole page: a title bar over a few content blocks.
export function PageSkeleton() {
  return (
    <Stack>
      <Skeleton height={32} width="40%" />
      <Skeleton height={120} />
      <Skeleton height={120} />
    </Stack>
  )
}

// The loading state of a section or card: a few text lines.
export function BlockSkeleton() {
  return (
    <Stack gap="xs">
      <Skeleton height={16} />
      <Skeleton height={16} />
      <Skeleton height={16} width="60%" />
    </Stack>
  )
}

// The loading state of a table: one bar per row, under the header the table draws itself.
export function TableSkeleton() {
  return (
    <Stack gap="xs">
      {range(5).map((i) => (
        <Skeleton key={i} height={36} />
      ))}
    </Stack>
  )
}
