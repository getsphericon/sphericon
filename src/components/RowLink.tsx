import { Anchor } from '@mantine/core'
import type { LinkOptions } from '@tanstack/react-router'
import type { ReactNode } from 'react'

import { AnchorLink } from './RouterLink.tsx'

// A row's name in the color of the row's text, without the underline the theme gives a link.
const rowName = { c: 'inherit', underline: 'never' } as const

// RowLink is the name of a table's row as a link to the row's page, the target of the table's
// `rowClick.link` (docs/standards/ui.md, "Lists and tables"): it makes the row reachable by
// keyboard and lets it open in a new tab. It reads as the row's text, not as a link: the whole row
// is the click target, which its highlight and pointer show, and a blue underlined name in every
// row would mark one cell as the target. Mantine's focus ring still shows it to the keyboard. A row
// whose target is gone (null) shows its name as plain text.
export function RowLink({
  link,
  children,
}: {
  link: LinkOptions | null
  children: ReactNode
}): ReactNode {
  if (link === null) {
    return children
  }
  return (
    <AnchorLink {...link} {...rowName}>
      {children}
    </AnchorLink>
  )
}

// RowButton is the name of a row whose click opens a modal (`rowClick.open`), as a button that
// opens the same: the row reachable by keyboard, and read as the row's text as a RowLink is. A
// browser centers a button's text, which a name of several lines shows: it starts at the left as
// the row's other text does.
export function RowButton({ onClick, children }: { onClick: () => void; children: ReactNode }) {
  return (
    <Anchor component="button" type="button" ta="start" onClick={onClick} {...rowName}>
      {children}
    </Anchor>
  )
}
