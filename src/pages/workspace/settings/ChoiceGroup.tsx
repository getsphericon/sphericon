import { SimpleGrid, Stack, Title } from '@mantine/core'
import type { ReactNode } from 'react'

// A titled group of a catalog's choices. `order` is the level of its title: 2 on a page, 3 in a dialog.
export function ChoiceGroup({
  title,
  order,
  children,
}: {
  title: string
  order: 2 | 3
  children: ReactNode
}) {
  return (
    <Stack gap="xs">
      <Title order={order}>{title}</Title>
      <SimpleGrid cols={{ base: 1, sm: 2 }} spacing="sm">
        {children}
      </SimpleGrid>
    </Stack>
  )
}
