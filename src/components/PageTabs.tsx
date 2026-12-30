import { Stack, Tabs } from '@mantine/core'
import { Link, useMatchRoute, useParams } from '@tanstack/react-router'
import type { ReactNode } from 'react'

import { Route as workspaceRoute } from '../routes/workspaces/$workspaceId/route.tsx'
import type { PageTabSet } from './pageTabSets.ts'

// The tabs of pages that share an entry, around the content of the one on screen. A tab is a link
// to its page's own address.
export function PageTabs({ set, children }: { set: PageTabSet; children: ReactNode }) {
  const { workspaceId } = useParams({ from: workspaceRoute.id })
  const matchRoute = useMatchRoute()
  const current =
    set.tabs.find(({ route }) =>
      Boolean(matchRoute({ to: route.to, params: { workspaceId }, fuzzy: true })),
    ) ?? set.tabs[0]
  const active = current.route.to
  return (
    <Tabs value={active} renderRoot={(props) => <Stack {...props} flex={1} />}>
      <Tabs.List aria-label={set.title}>
        {set.tabs.map(({ route, label }) => (
          <Tabs.Tab
            key={route.to}
            value={route.to}
            renderRoot={(props) => (
              <Link {...props} to={route.to} params={{ workspaceId }} preload="intent" />
            )}
          >
            {label}
          </Tabs.Tab>
        ))}
      </Tabs.List>
      <Tabs.Panel value={active} pt="md" renderRoot={(props) => <Stack {...props} flex={1} />}>
        {children}
      </Tabs.Panel>
    </Tabs>
  )
}
