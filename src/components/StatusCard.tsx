import { Card, Stack } from '@mantine/core'
import type { ReactNode } from 'react'

import { CenteredLayout } from './CenteredLayout.tsx'

// The centred card a mailed link lands on, saying how following it went.
export function StatusCard({ children }: { children: ReactNode }) {
  return (
    <CenteredLayout maw={460} align="center">
      <Card withBorder w="100%" padding="xl">
        <Stack align="center" gap="sm">
          {children}
        </Stack>
      </Card>
    </CenteredLayout>
  )
}
