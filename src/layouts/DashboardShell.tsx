import {
  AppShell,
  Box,
  Burger,
  Group,
  Indicator,
  ScrollArea,
  Stack,
  Text,
  useAppShellResize,
} from '@mantine/core'
import type { AppShellResizeSizes } from '@mantine/core'
import { useDisclosure, useLocalStorage } from '@mantine/hooks'
import { Outlet, useLocation } from '@tanstack/react-router'
import { useEffect, useState } from 'react'
import type { ReactElement, ReactNode } from 'react'
import { useTranslation } from 'react-i18next'

import { HelpMenu } from '../components/HelpMenu.tsx'
import { PageTrailContext } from '../components/pageTrailContext.ts'
import { ThemeToggle } from '../components/ThemeToggle.tsx'

const HEADER_HEIGHT = 48
const NAVBAR_WIDTH = 260
const NAVBAR_SIZES_KEY = 'sphericon-navbar-sizes'

// SidebarToggle is the burger that opens the sidebar over the page on a narrow viewport. A hidden
// sidebar hides its count of what needs attention, so the button then carries a dot, and its name
// says the count (ADR 0275).
function SidebarToggle({
  opened,
  onClick,
  attentionCount,
}: {
  opened: boolean
  onClick: () => void
  attentionCount: number
}) {
  const { t } = useTranslation()
  const marked = !opened && attentionCount > 0
  const label = marked
    ? t(($) => $.accessibility.toggleNavigationAttention, { count: attentionCount })
    : t(($) => $.accessibility.toggleNavigation)
  return (
    <Indicator display="flex" color="yellow" offset={4} disabled={!marked}>
      <Burger opened={opened} onClick={onClick} size="sm" aria-label={label} />
    </Indicator>
  )
}

// DashboardShell is the common authenticated chrome shared by the workspace-scoped, account
// (workspace-independent) and console layouts (ADR 0352). The sidebar is as high as the window and
// reads from the top: what its pages are of (`context`, the Workspace's menu; the app's name where
// there is none), their navigation, which scrolls, and at the foot the person (`person`, their
// menu). It is set apart by its surface, with no lines. The header, beside it, keeps the path from
// `home` to the page (PageHeader's `trail`, ADR 0395), the help menu and the color scheme, all muted:
// they serve the page and never compete with it. On a narrow viewport the sidebar covers the page behind a burger in the
// header, so it holds one of its own to close it (Mantine's alt layout); it also closes whenever the
// route changes. On a wider one it is always shown, and its edge drags to another width (Mantine's
// resizable AppShell), which stays in the browser's storage from visit to visit, as Mantine documents.
export function DashboardShell({
  context,
  home,
  sidebar,
  person,
  version,
  banner,
  content,
  attentionCount = 0,
}: {
  /** What the pages apply to (the Workspace's menu), at the top of the sidebar. */
  context?: ReactNode
  /** The link to the page the others are under, first in the path to each of them (ADR 0395). */
  home?: ReactElement | undefined
  sidebar: ReactNode
  /** The signed-in person's menu, at the foot of the sidebar. */
  person: ReactNode
  /** The end of the help menu: the running version, where a User is signed in. A Staff member reads it
   * on the Instance page. */
  version?: ReactNode
  /** A notice shown above every routed page (e.g. a workspace suspension). */
  banner?: ReactNode
  /** Shown instead of the bare routed page (e.g. a Workspace withheld by its Two-factor requirement,
   * or the routed page in a column of its own width). */
  content?: ReactNode
  /** How many things the sidebar says need attention: while it is hidden, its button says so. */
  attentionCount?: number
}) {
  const { t } = useTranslation()
  const [opened, { toggle, close }] = useDisclosure(false)
  // Read on the first render, not in an effect (Mantine's default for server rendering, which this
  // app does not do): a widened sidebar would otherwise show at its default and then move.
  const [navbarSizes, setNavbarSizes, removeNavbarSizes] = useLocalStorage<AppShellResizeSizes>({
    key: NAVBAR_SIZES_KEY,
    defaultValue: {},
    getInitialValueInEffect: false,
  })
  const resize = useAppShellResize({
    // contractcopy-ignore-next-line -- a width in pixels that only equals a length limit
    navbar: { min: 200, max: 420, label: t(($) => $.accessibility.resizeNavigation) },
    initialSizes: navbarSizes,
    onResizeEnd: setNavbarSizes,
  })
  // A double click on the edge puts the default width back without telling onResizeEnd, as
  // Mantine documents: the stored width goes with it, or the next visit would bring it back. Only
  // a reset leaves the navbar with no size while one is stored, which it otherwise starts from.
  const widthReset = resize.navbar.size === undefined && navbarSizes.navbar !== undefined
  useEffect(() => {
    if (widthReset) {
      removeNavbarSizes()
    }
  }, [widthReset, removeNavbarSizes])
  const [trailSlot, setTrailSlot] = useState<HTMLElement | null>(null)
  const pathname = useLocation({ select: (location) => location.pathname })

  // Close the mobile drawer after navigating so the overlay never lingers
  // (derived during render, the documented alternative to setState in an effect).
  const [drawerPath, setDrawerPath] = useState(pathname)
  if (drawerPath !== pathname) {
    setDrawerPath(pathname)
    close()
  }

  return (
    <AppShell
      layout="alt"
      header={{ height: HEADER_HEIGHT }}
      navbar={{
        width: NAVBAR_WIDTH,
        breakpoint: 'sm',
        collapsed: { mobile: !opened },
      }}
      resize={resize}
      padding="md"
    >
      <AppShell.Header>
        <Group h="100%" px="md" justify="space-between" wrap="nowrap">
          <Box hiddenFrom="sm">
            <SidebarToggle opened={opened} onClick={toggle} attentionCount={attentionCount} />
          </Box>
          <Box ref={setTrailSlot} flex={1} miw={0} />
          <Group gap="xs" wrap="nowrap">
            <HelpMenu>{version}</HelpMenu>
            <ThemeToggle />
          </Group>
        </Group>
      </AppShell.Header>

      <AppShell.Navbar withBorder={false} bg="var(--mantine-color-surface-sunken)">
        <AppShell.Section px="md" pt="xs">
          <Group gap="xs" wrap="nowrap">
            <Box flex={1} miw={0}>
              {context ?? (
                <Text fz="h4" fw="bold" px="sm" py="xs">
                  {t(($) => $.app.name)}
                </Text>
              )}
            </Box>
            <Burger
              opened
              onClick={close}
              size="sm"
              hiddenFrom="sm"
              aria-label={t(($) => $.accessibility.closeNavigation)}
            />
          </Group>
        </AppShell.Section>
        <AppShell.Section grow component={ScrollArea} scrollFade="y">
          <Box p="md">{sidebar}</Box>
        </AppShell.Section>
        <AppShell.Section px="md" pb="xs">
          {person}
        </AppShell.Section>
      </AppShell.Navbar>

      {/* The title has the line of its own text over it, so with xs it is as far under the header's line
          as the path is over it. */}
      <AppShell.Main
        id="main-content"
        tabIndex={-1}
        pt="calc(var(--app-shell-header-offset, 0rem) + var(--mantine-spacing-xs))"
      >
        {/* The main area's free height (the viewport less the header and the page's padding), as
            a column: a page whose root takes flex={1} fills it, so an empty list or report centers
            its CenteredEmptyState on the page. A page that does not stays at the top as before. */}
        <Stack
          gap={0}
          mih="calc(100dvh - var(--app-shell-header-offset, 0rem) - var(--mantine-spacing-xs) - var(--app-shell-padding))"
        >
          {banner}
          <PageTrailContext value={{ slot: trailSlot, home }}>
            {content ?? <Outlet />}
          </PageTrailContext>
        </Stack>
      </AppShell.Main>
    </AppShell>
  )
}
