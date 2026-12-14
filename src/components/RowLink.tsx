import { Anchor } from '@mantine/core'
import type { LinkOptions } from '@tanstack/react-router'
import type { ReactNode } from 'react'

import { AnchorLink } from './RouterLink.tsx'

// RowLink is the name of a table's row as a link to the row's page, the target of the table's
// `rowClick.link` (docs/standards/ui.md, "Lists and tables"): it makes the row reachable by
// keyboard and lets it open in a new tab. It is Mantine's plain link, as Cloudscape's table names
// a row with the link in its first column. A row whose target is gone (null) shows its name as
// plain text.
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

// RowButton is the name of a row whose click opens a modal (`rowClick.open`), as a button that
// opens the same: the row reachable by keyboard, Mantine's plain link as a RowLink is.
export function RowButton({ onClick, children }: { onClick: () => void; children: ReactNode }) {
  return (
    <Anchor component="button" type="button" onClick={onClick}>
      {children}
    </Anchor>
  )
}
