import type { ButtonProps } from '@mantine/core'

// A control in a page header (Add, Edit, View, a state action besides Publish): Mantine's `default`
// variant (the page's background and a light border, in both color schemes), size sm, so the content below takes the
// eye and not the header. Its icon goes at the left of the label (`leftSection`); the right is a
// menu's chevron (docs/standards/ui.md, "Page header").
export const headerControl = {
  variant: 'default',
  size: 'sm',
  fw: 500,
} as const satisfies ButtonProps
