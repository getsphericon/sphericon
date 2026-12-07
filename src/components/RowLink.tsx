import type { LinkOptions } from '@tanstack/react-router'
import type { ReactNode } from 'react'

import { AnchorLink } from './RouterLink.tsx'

// RowLink is the name of a table's row as a link to the row's page, the target of the table's
// `rowClick.link` (docs/standards/ui.md, "Lists and tables"): it makes the row reachable by
// keyboard and lets it open in a new tab. It looks like the row's text (its color, weight 500, no
// underline), since the whole row is the target and the name is not singled out. A row whose target
// is gone (null) shows its name as plain text.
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
    <AnchorLink inherit c="inherit" fw={500} underline="never" {...link}>
      {children}
    </AnchorLink>
  )
}
