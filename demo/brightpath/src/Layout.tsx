import { AppShell, Badge, Burger, Button, Container, Group, Menu, Title } from '@mantine/core'
import type { ReactNode } from 'react'
import { Link, NavLink, Outlet } from 'react-router'

import { useCart } from './cartContext.ts'
import { Overlays } from './prototype-site-messages/displays.tsx'
import { InboxEntry, PhoneSignOut } from './prototype-site-messages/inbox.tsx'
import { DEVICE, SiteMessagesProvider } from './prototype-site-messages/sdk.tsx'

function NavButton({ to, children }: { to: string; children: ReactNode }) {
  return (
    <Button component={NavLink} to={to} variant="subtle">
      {children}
    </Button>
  )
}

function Shell() {
  const cart = useCart()

  return (
    <AppShell header={{ height: 60 }} padding="md">
      <AppShell.Header>
        <Group h="100%" px="md" justify="space-between" wrap="nowrap">
          <Title order={3}>Brightpath</Title>
          <Group gap="xs" wrap="nowrap">
            <Group gap="xs" visibleFrom="sm" wrap="nowrap">
              <NavButton to="/">Courses</NavButton>
              <NavButton to="/pricing">Pricing</NavButton>
              <NavButton to="/forms">Forms</NavButton>
              <NavButton to="/signup">Sign up</NavButton>
              <NavButton to="/cart">
                Cart{' '}
                <Badge ml={4} size="sm" circle>
                  {cart.items.length}
                </Badge>
              </NavButton>
            </Group>
            {/* PROTOTYPE (#3045): the Inbox entry and a phone menu. */}
            {DEVICE && <InboxEntry />}
            {DEVICE && (
              <Menu position="bottom-end">
                <Menu.Target>
                  <Burger hiddenFrom="sm" aria-label="Menu" />
                </Menu.Target>
                <Menu.Dropdown>
                  <Menu.Item component={Link} to="/">
                    Courses
                  </Menu.Item>
                  <Menu.Item component={Link} to="/pricing">
                    Pricing
                  </Menu.Item>
                  <Menu.Item component={Link} to="/cart">
                    Cart ({cart.items.length})
                  </Menu.Item>
                  <PhoneSignOut />
                </Menu.Dropdown>
              </Menu>
            )}
          </Group>
        </Group>
      </AppShell.Header>
      <AppShell.Main>
        <Container size="md">
          <Outlet />
        </Container>
      </AppShell.Main>
      {DEVICE && <Overlays />}
    </AppShell>
  )
}

export function Layout() {
  return DEVICE ? (
    <SiteMessagesProvider device={DEVICE}>
      <Shell />
    </SiteMessagesProvider>
  ) : (
    <Shell />
  )
}
