import { createFileRoute } from '@tanstack/react-router'

import { consoleSection } from '#edition/console.ts'

import { i18n } from '../../../i18n.ts'
import { pageHead } from '../../../utils/pageHead.ts'

// The Staff console's home. A Staff console that offers its Edition's section opens there (ADR 0063); the core
// home is for the Staff console without one.
export const Route = createFileRoute('/console/_authed/')({
  beforeLoad: ({ context }) => {
    const { features, staff } = context
    if (consoleSection?.offered({ features, can: (p) => staff.permissions.includes(p) })) {
      throw consoleSection.redirect()
    }
  },
  head: (context) =>
    pageHead(
      context,
      i18n.t(($) => $.console.home.title),
    ),
})
