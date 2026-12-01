import type { ButtonProps } from '@mantine/core'

// A control in a page header (Add, Edit, View, a state action besides Publish): the theme's `quiet`
// variant (no fill, a light border, in both color schemes), size sm, so the content below takes the
// eye and not the header (docs/standards/ui.md, "Page header").
export const headerControl = {
  variant: 'quiet',
  size: 'sm',
  fw: 500,
} as const satisfies ButtonProps
