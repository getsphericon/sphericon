import { AppShell, Box, Burger, Group, NavLink, ScrollArea, Stack, Title } from '@mantine/core'
import { useDisclosure } from '@mantine/hooks'
import { IconBook } from '@tabler/icons-react'
import { Outlet, useLocation } from '@tanstack/react-router'
import { useState } from 'react'
import type { ReactNode } from 'react'
import { useTranslation } from 'react-i18next'

import { ThemeToggle } from '../components/ThemeToggle.tsx'
import { DOCS_URL } from '../utils/docs.ts'

// DashboardShell is the common authenticated chrome shared by the
// workspace-scoped and account (workspace-independent) layouts: the brand
// header with a right-side slot, the sidebar, and the routed main area. The sidebar is Mantine's
// sections: what it applies to on top (the Workspace switcher), the navigation in the middle, which
// scrolls, and the link to the documentation at the bottom.
// On narrow viewports the sidebar collapses behind a burger; it reopens per
// navigation and auto-closes whenever the route changes.
export function DashboardShell({
  sidebarTop,
  sidebar,
  headerRight,
  banner,
  content,
}: {
  /** Above the navigation, outside its scroll (e.g. the Workspace switcher). */
  sidebarTop?: ReactNode
  sidebar: ReactNode
  headerRight?: ReactNode
  /** A notice shown above every routed page (e.g. a workspace suspension). */
  banner?: ReactNode
  /** Shown instead of the routed page (e.g. a Workspace withheld by its Two-factor requirement). */
  content?: ReactNode
}) {
  const { t } = useTranslation()
  const [opened, { toggle, close }] = useDisclosure(false)
  const pathname = useLocation({ select: (location) => location.pathname })

  // Close the mobile drawer after navigating so the overlay never lingers
  // (derived during render, the documented alternative to setState in an effect).
  const [drawerPath, setDrawerPath] = useState(pathname)
  if (drawerPath !== pathname) {
    setDrawerPath(pathname)
    close()
  }

  return (
    // Below the message editor's menu over the selected text (its stylesheet gives it 50), which
    // otherwise slides under the navbar when the selection is near the left edge of the sheet.
    <AppShell
      zIndex={40}
      header={{ height: 64 }}
      navbar={{ width: 260, breakpoint: 'sm', collapsed: { mobile: !opened } }}
      padding="md"
    >
      <AppShell.Header>
        <Group h="100%" px={{ base: 'xs', sm: 'md' }} justify="space-between" wrap="nowrap">
          <Group gap="sm" wrap="nowrap">
            <Burger
              opened={opened}
              onClick={toggle}
              hiddenFrom="sm"
              size="sm"
              aria-label={t(($) => $.accessibility.toggleNavigation)}
            />
            <Title order={3}>{t(($) => $.app.name)}</Title>
          </Group>
          <Group gap="sm" wrap="nowrap" flex={1} miw={0} justify="flex-end">
            {headerRight}
            <ThemeToggle />
          </Group>
        </Group>
      </AppShell.Header>

      <AppShell.Navbar>
        {sidebarTop ? (
          <AppShell.Section p="md" pb={0}>
            {sidebarTop}
          </AppShell.Section>
        ) : null}
        <AppShell.Section grow component={ScrollArea} scrollFade="y">
          <Box p="md">{sidebar}</Box>
        </AppShell.Section>
        <AppShell.Section p="md" pt={0}>
          <NavLink
            href={DOCS_URL}
            target="_blank"
            rel="noreferrer"
            label={t(($) => $.nav.docs)}
            leftSection={<IconBook size={18} />}
          />
        </AppShell.Section>
      </AppShell.Navbar>

      <AppShell.Main id="main-content" tabIndex={-1}>
        {/* The main area's free height (the viewport less the header and the shell's padding), as
            a column: a page whose root takes flex={1} fills it, so an empty list or report centers
            its CenteredEmptyState on the page. A page that does not stays at the top as before. */}
        <Stack
          gap={0}
          mih="calc(100dvh - var(--app-shell-header-offset, 0rem) - 2 * var(--app-shell-padding))"
        >
          {banner}
          {content ?? <Outlet />}
        </Stack>
      </AppShell.Main>
    </AppShell>
  )
}
