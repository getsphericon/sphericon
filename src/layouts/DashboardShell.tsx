import {
  AppShell,
  Box,
  Burger,
  Button,
  Group,
  NavLink,
  ScrollArea,
  Stack,
  Title,
  useAppShellResize,
} from '@mantine/core'
import type { AppShellResizeSizes } from '@mantine/core'
import { useDisclosure, useLocalStorage } from '@mantine/hooks'
import { IconBook } from '@tabler/icons-react'
import { Outlet, useLocation } from '@tanstack/react-router'
import { useEffect, useState } from 'react'
import type { ReactNode } from 'react'
import { useTranslation } from 'react-i18next'

import { ThemeToggle } from '../components/ThemeToggle.tsx'
import { DOCS_URL } from '../utils/docs.ts'

const NAVBAR_WIDTH = 260
const NAVBAR_OPENED_KEY = 'sphericon-navbar-opened'
const NAVBAR_SIZES_KEY = 'sphericon-navbar-sizes'

// DashboardShell is the common authenticated chrome shared by the workspace-scoped, account
// (workspace-independent) and console layouts. The header is Mantine's three zones: at the left the
// brand and the documentation, in the middle the layout's search (`headerCenter`), at the right
// what the pages apply to (`context`, the Workspace switcher), the account menu (`headerRight`) and
// the color scheme. The two sides share the room
// left of the middle equally, so it stays in the center. The sidebar is Mantine's sections: the
// navigation, which scrolls, and at the bottom what stands apart from it (the settings). On narrow
// viewports the header keeps no room for the context and the documentation, so they sit at the top
// and the foot of the sidebar, which collapses behind a burger; it reopens per navigation and
// auto-closes whenever the route changes. On wider ones a burger of its own hides and shows it, and
// its edge drags to another width (Mantine's resizable AppShell); both stay in the browser's
// storage from visit to visit, as Mantine documents.
export function DashboardShell({
  context,
  sidebar,
  sidebarBottom,
  headerCenter,
  headerRight,
  banner,
  content,
}: {
  /** What the pages apply to (e.g. the Workspace switcher): at the right of the header, or on top
   * of the sidebar on a narrow viewport. */
  context?: ReactNode
  sidebar: ReactNode
  /** Below the navigation, outside its scroll (e.g. the settings). */
  sidebarBottom?: ReactNode
  /** The middle of the header (e.g. the search). */
  headerCenter?: ReactNode
  /** Before the color scheme, at the end of the header (the account menu). */
  headerRight?: ReactNode
  /** A notice shown above every routed page (e.g. a workspace suspension). */
  banner?: ReactNode
  /** Shown instead of the routed page (e.g. a Workspace withheld by its Two-factor requirement). */
  content?: ReactNode
}) {
  const { t } = useTranslation()
  const [opened, { toggle, close }] = useDisclosure(false)
  // Its own state: the mobile drawer closes on every navigation, the desktop sidebar does not.
  // Read on the first render, not in an effect (Mantine's default for server rendering, which this
  // app does not do): a hidden or widened sidebar would otherwise show at its default and then move.
  const [desktopOpened, setDesktopOpened] = useLocalStorage({
    key: NAVBAR_OPENED_KEY,
    defaultValue: true,
    getInitialValueInEffect: false,
  })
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
      navbar={{
        width: NAVBAR_WIDTH,
        breakpoint: 'sm',
        collapsed: { mobile: !opened, desktop: !desktopOpened },
      }}
      resize={resize}
      padding="md"
    >
      <AppShell.Header>
        <Group h="100%" px={{ base: 'xs', sm: 'md' }} gap="sm" wrap="nowrap">
          <Group gap="sm" wrap="nowrap" flex={1}>
            <Burger
              opened={opened}
              onClick={toggle}
              hiddenFrom="sm"
              size="sm"
              aria-label={t(($) => $.accessibility.toggleNavigation)}
            />
            <Burger
              opened={desktopOpened}
              onClick={() => setDesktopOpened((current) => !current)}
              visibleFrom="sm"
              size="sm"
              aria-label={t(($) => $.accessibility.toggleNavigation)}
            />
            <Title order={3}>{t(($) => $.app.name)}</Title>
            {/* A word, not an icon: the header's other controls are icons already, and a row of
                them reads as a puzzle. */}
            <Button
              component="a"
              href={DOCS_URL}
              target="_blank"
              rel="noreferrer"
              variant="subtle"
              color="gray"
              visibleFrom="sm"
            >
              {t(($) => $.nav.docs)}
            </Button>
          </Group>
          {headerCenter}
          <Group gap="sm" wrap="nowrap" flex={1} justify="flex-end">
            {context ? (
              <Box visibleFrom="sm" w={240}>
                {context}
              </Box>
            ) : null}
            {headerRight}
            <ThemeToggle />
          </Group>
        </Group>
      </AppShell.Header>

      <AppShell.Navbar>
        {context ? (
          <AppShell.Section p="md" pb={0} hiddenFrom="sm">
            {context}
          </AppShell.Section>
        ) : null}
        <AppShell.Section grow component={ScrollArea} scrollFade="y">
          <Box p="md">{sidebar}</Box>
        </AppShell.Section>
        <AppShell.Section p="md" pt={0}>
          {sidebarBottom}
          <NavLink
            href={DOCS_URL}
            target="_blank"
            rel="noreferrer"
            label={t(($) => $.nav.docs)}
            leftSection={<IconBook size={18} />}
            hiddenFrom="sm"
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
