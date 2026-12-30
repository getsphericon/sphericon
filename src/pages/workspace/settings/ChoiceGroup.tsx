import { SimpleGrid, Stack, Title } from '@mantine/core'
import type { ReactNode } from 'react'

// A titled group of a catalog's choices.
export function ChoiceGroup({ title, children }: { title: string; children: ReactNode }) {
  return (
    <Stack gap="xs">
      <Title order={3}>{title}</Title>
      <SimpleGrid cols={{ base: 1, sm: 2 }} spacing="sm">
        {children}
      </SimpleGrid>
    </Stack>
  )
}
