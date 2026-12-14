import { Anchor } from '@mantine/core'
import type { LinkOptions } from '@tanstack/react-router'
import type { ReactNode } from 'react'

import { AnchorLink } from './RouterLink.tsx'

// RowLink is the name of a table's row as a link to the row's page, in the first column
// (docs/standards/ui.md, "Lists and tables"): the one way the row opens, reachable by keyboard and
// in a new tab. A plain Mantine link, as the theme styles it. A row whose target is gone (null)
// shows its name as plain text.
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
  return <AnchorLink {...link}>{children}</AnchorLink>
}

// RowButton is the name of a row shown in a modal, as a button that opens it, in the first column:
// it is a plain Mantine `Anchor` like a RowLink.
export function RowButton({ onClick, children }: { onClick: () => void; children: ReactNode }) {
  return (
    <Anchor component="button" type="button" onClick={onClick}>
      {children}
    </Anchor>
  )
}
