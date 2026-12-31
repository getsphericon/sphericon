import { useProps } from '@mantine/core'
import type { Icon as TablerIcon, IconProps } from '@tabler/icons-react'

// Icon draws a Tabler icon the way the frontend shows one: its size comes from the theme, and it is
// hidden from a screen reader, since the text or the control beside it says the same. A screen names
// only the icon, and a size where docs/standards/ui.md, "Icons", has another.
export function Icon(props: { icon: TablerIcon } & Omit<IconProps, 'aria-hidden' | 'stroke'>) {
  const { icon: Glyph, ...rest } = useProps('Icon', null, props)
  return <Glyph aria-hidden {...rest} />
}
