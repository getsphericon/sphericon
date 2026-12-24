import { Stack } from '@mantine/core'
import type { ReactNode } from 'react'

// ChartFigure is a chart under its accessible name (docs/standards/ui.md, "Charts"): a chart is
// drawn as SVG that says nothing of what it shows.
export function ChartFigure({ label, children }: { label: string; children: ReactNode }) {
  return (
    <Stack component="figure" aria-label={label} m={0}>
      {children}
    </Stack>
  )
}
