import { createFileRoute, redirect } from '@tanstack/react-router'

import { Route as consoleHomeRoute } from '#core/routes/console/_authed/index.tsx'

import { consoleSection } from '../../../../console.ts'

// The Enterprise sections of the console (ADR 0063): reachable only when the server serves them,
// otherwise a link or a typed URL lands on the console home.
export const Route = createFileRoute('/console/_authed/_enterprise')({
  beforeLoad: ({ context }) => {
    const { features, staff } = context
    if (!consoleSection.offered({ features, can: (p) => staff.permissions.includes(p) })) {
      throw redirect({ to: consoleHomeRoute.to })
    }
  },
})
