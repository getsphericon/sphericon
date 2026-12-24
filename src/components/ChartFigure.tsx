import { Stack } from '@mantine/core'
import type { ReactNode } from 'react'

// ChartFigure is a chart under its accessible name (docs/standards/ui.md, "Charts"): a Mantine
// chart reads out its points but has no name of what it draws.
export function ChartFigure({ label, children }: { label: string; children: ReactNode }) {
  return (
    <Stack component="figure" aria-label={label} m={0}>
      {children}
    </Stack>
  )
}
