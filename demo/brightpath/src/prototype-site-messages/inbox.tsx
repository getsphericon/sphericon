// PROTOTYPE — throwaway (getsphericon/sphericon#3045). Three structurally different Inboxes,
// chosen by `?variant=`:
//   A  Bell: an icon with the unread count; a popover list that expands an item in place.
//   B  Drawer: a "Messages" text button with a count; a side drawer, list then detail.
//   C  Account page: a dot on the account menu, no number; an Inbox page with list and detail.
// Read and unread, remove, and the opt-out are the only actions (ADR 0322, 0323).
import {
  ActionIcon,
  Anchor,
  Avatar,
  Badge,
  Box,
  Button,
  Divider,
  Drawer,
  Grid,
  Group,
  Indicator,
  Menu,
  Paper,
  Popover,
  ScrollArea,
  Stack,
  Text,
  Title,
  UnstyledButton,
} from '@mantine/core'
import { useState } from 'react'
import { Link } from 'react-router'

import { OptOutLink } from './displays.tsx'
import { useSiteMessages, VARIANT } from './sdk.tsx'
import type { SiteMessage } from './server.ts'

const sentLabel = (message: SiteMessage) =>
  new Date(message.sentAt).toLocaleDateString(undefined, { month: 'short', day: 'numeric' })

function BellIcon() {
  return (
    <svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" aria-hidden>
      <path d="M6 8a6 6 0 1 1 12 0c0 7 3 9 3 9H3s3-2 3-9" />
      <path d="M10.3 21a1.94 1.94 0 0 0 3.4 0" />
    </svg>
  )
}

function Actions({ message, onFollow }: { message: SiteMessage; onFollow?: () => void }) {
  const sdk = useSiteMessages()
  if (!sdk) {
    return null
  }
  return (
    <Group gap="xs" wrap="wrap">
      <Button
        size="xs"
        onClick={() => {
          onFollow?.()
          sdk.follow(message)
        }}
      >
        {message.buttonLabel}
      </Button>
      <Button size="xs" variant="subtle" onClick={() => sdk.setRead(message, false)}>
        Mark unread
      </Button>
      <Button size="xs" variant="subtle" color="red" onClick={() => sdk.remove(message)}>
        Remove
      </Button>
      <OptOutLink />
    </Group>
  )
}

function UnreadDot({ unread }: { unread: boolean }) {
  return (
    <Box
      w={8}
      h={8}
      style={{ borderRadius: 4, flex: 'none', background: unread ? 'var(--mantine-color-blue-6)' : 'transparent' }}
      aria-label={unread ? 'Unread' : undefined}
    />
  )
}

function Empty({ children }: { children: string }) {
  return (
    <Text c="dimmed" size="sm" p="md" ta="center">
      {children}
    </Text>
  )
}

// --- A: the bell.

function BellInbox() {
  const sdk = useSiteMessages()
  const [opened, setOpened] = useState(false)
  const [expanded, setExpanded] = useState<string | null>(null)
  if (!sdk) {
    return null
  }
  return (
    <Popover opened={opened} onChange={setOpened} width={340} position="bottom-end" shadow="md" trapFocus>
      <Popover.Target>
        <Indicator label={sdk.unread} size={16} disabled={sdk.unread === 0} offset={4}>
          <ActionIcon
            variant="subtle"
            size="lg"
            aria-label={`Messages, ${sdk.unread} unread`}
            onClick={() => setOpened((o) => !o)}
          >
            <BellIcon />
          </ActionIcon>
        </Indicator>
      </Popover.Target>
      <Popover.Dropdown p={0} maw="calc(100vw - 16px)">
        <Group justify="space-between" p="sm">
          <Text fw={700}>Messages</Text>
          <Text size="xs" c="dimmed">
            {sdk.unread} unread
          </Text>
        </Group>
        <Divider />
        <ScrollArea.Autosize mah={420}>
          {sdk.inbox.length === 0 && <Empty>Nothing here yet. Offers and news from Brightpath land here.</Empty>}
          {sdk.inbox.map((message) => {
            const open = expanded === message.id
            return (
              <Box key={message.id} p="sm" style={{ borderBottom: '1px solid var(--mantine-color-default-border)' }}>
                <UnstyledButton
                  w="100%"
                  aria-expanded={open}
                  onClick={() => {
                    setExpanded(open ? null : message.id)
                    if (!open && !message.read) {
                      sdk.setRead(message, true)
                    }
                  }}
                >
                  <Group wrap="nowrap" gap="xs">
                    <UnreadDot unread={!message.read} />
                    <Text size="sm" fw={message.read ? 400 : 700} style={{ flex: 1 }}>
                      {message.title}
                    </Text>
                    <Text size="xs" c="dimmed">
                      {sentLabel(message)}
                    </Text>
                  </Group>
                </UnstyledButton>
                {open && (
                  <Stack gap="xs" mt="xs" pl={16}>
                    <Text size="sm">{message.body}</Text>
                    <Actions message={message} onFollow={() => setOpened(false)} />
                  </Stack>
                )}
              </Box>
            )
          })}
        </ScrollArea.Autosize>
      </Popover.Dropdown>
    </Popover>
  )
}

// --- B: the drawer.

function DrawerInbox() {
  const sdk = useSiteMessages()
  const [opened, setOpened] = useState(false)
  const [selected, setSelected] = useState<string | null>(null)
  if (!sdk) {
    return null
  }
  const message = sdk.inbox.find((candidate) => candidate.id === selected)
  return (
    <>
      <Button variant="light" onClick={() => setOpened(true)} rightSection={sdk.unread > 0 ? <Badge size="sm" circle>{sdk.unread}</Badge> : undefined}>
        Messages
      </Button>
      <Drawer
        opened={opened}
        onClose={() => {
          setOpened(false)
          setSelected(null)
        }}
        position="right"
        size="md"
        title={message ? undefined : 'Messages'}
        styles={{ content: { maxWidth: '100vw' } }}
      >
        {message ? (
          <Stack>
            <Anchor component="button" type="button" size="sm" onClick={() => setSelected(null)} ta="left">
              ← All messages
            </Anchor>
            <Title order={3}>{message.title}</Title>
            <Text size="xs" c="dimmed">
              {sentLabel(message)}
            </Text>
            <Text>{message.body}</Text>
            <Actions message={message} onFollow={() => setOpened(false)} />
          </Stack>
        ) : (
          <Stack gap={0}>
            {sdk.inbox.length === 0 && <Empty>No messages. When Brightpath has something for you, it waits here.</Empty>}
            {sdk.inbox.map((item) => (
              <UnstyledButton
                key={item.id}
                p="sm"
                style={{ borderBottom: '1px solid var(--mantine-color-default-border)' }}
                onClick={() => {
                  setSelected(item.id)
                  if (!item.read) {
                    sdk.setRead(item, true)
                  }
                }}
              >
                <Group wrap="nowrap" gap="xs" align="flex-start">
                  <UnreadDot unread={!item.read} />
                  <Stack gap={2} style={{ flex: 1 }}>
                    <Text size="sm" fw={item.read ? 400 : 700}>
                      {item.title}
                    </Text>
                    <Text size="xs" c="dimmed" lineClamp={1}>
                      {item.body}
                    </Text>
                  </Stack>
                  <Text size="xs" c="dimmed">
                    {sentLabel(item)}
                  </Text>
                </Group>
              </UnstyledButton>
            ))}
          </Stack>
        )}
      </Drawer>
    </>
  )
}

// --- C: the account menu and the Inbox page.

function AccountMenu() {
  const sdk = useSiteMessages()
  if (!sdk) {
    return null
  }
  return (
    <Menu position="bottom-end" width={220}>
      <Menu.Target>
        <UnstyledButton aria-label={`Account, ${sdk.unread} unread messages`}>
          <Indicator disabled={sdk.unread === 0} size={10} offset={3} color="red">
            <Avatar color="indigo" radius="xl" size="md">
              M
            </Avatar>
          </Indicator>
        </UnstyledButton>
      </Menu.Target>
      <Menu.Dropdown>
        <Menu.Label>Maya</Menu.Label>
        <Menu.Item component={Link} to="/inbox" rightSection={sdk.unread > 0 ? <Badge size="sm">{sdk.unread}</Badge> : undefined}>
          Inbox
        </Menu.Item>
        <Menu.Item component={Link} to="/cart">
          Your courses
        </Menu.Item>
        <Menu.Divider />
        <Menu.Item onClick={sdk.signOut}>Sign out</Menu.Item>
      </Menu.Dropdown>
    </Menu>
  )
}

export function InboxPage() {
  const sdk = useSiteMessages()
  const [selected, setSelected] = useState<string | null>(null)
  if (!sdk) {
    return <Text>The Inbox page exists only in the prototype (open it from a device frame).</Text>
  }
  if (!sdk.signedIn) {
    return <Text>Sign in to see your messages.</Text>
  }
  const message = sdk.inbox.find((candidate) => candidate.id === selected) ?? null
  return (
    <>
      <Title order={1} mb="md">
        Inbox
      </Title>
      {sdk.inbox.length === 0 ? (
        <Empty>Your Inbox is empty. Offers and course news from Brightpath show up here.</Empty>
      ) : (
        <Grid>
          <Grid.Col span={{ base: 12, sm: 5 }}>
            <Paper withBorder>
              {sdk.inbox.map((item) => (
                <UnstyledButton
                  key={item.id}
                  w="100%"
                  p="sm"
                  bg={item.id === selected ? 'var(--mantine-color-default-hover)' : 'transparent'}
                  style={{ borderBottom: '1px solid var(--mantine-color-default-border)' }}
                  onClick={() => {
                    setSelected(item.id)
                    if (!item.read) {
                      sdk.setRead(item, true)
                    }
                  }}
                >
                  <Group wrap="nowrap" gap="xs">
                    <UnreadDot unread={!item.read} />
                    <Text size="sm" fw={item.read ? 400 : 700} style={{ flex: 1 }}>
                      {item.title}
                    </Text>
                    <Text size="xs" c="dimmed">
                      {sentLabel(item)}
                    </Text>
                  </Group>
                </UnstyledButton>
              ))}
            </Paper>
          </Grid.Col>
          <Grid.Col span={{ base: 12, sm: 7 }}>
            {message ? (
              <Paper withBorder p="md">
                <Stack>
                  <Title order={3}>{message.title}</Title>
                  <Text>{message.body}</Text>
                  <Actions message={message} />
                </Stack>
              </Paper>
            ) : (
              <Text c="dimmed" size="sm" visibleFrom="sm">
                Pick a message.
              </Text>
            )}
          </Grid.Col>
        </Grid>
      )}
    </>
  )
}

// What the header shows, by variant.
export function InboxEntry() {
  const sdk = useSiteMessages()
  if (!sdk) {
    return null
  }
  if (!sdk.signedIn) {
    return (
      <Button variant="default" onClick={sdk.signIn}>
        Sign in as Maya
      </Button>
    )
  }
  if (VARIANT === 'C') {
    return <AccountMenu />
  }
  return (
    <Group gap="xs" wrap="nowrap">
      {VARIANT === 'B' ? <DrawerInbox /> : <BellInbox />}
      <Button variant="subtle" color="gray" onClick={sdk.signOut} visibleFrom="sm">
        Sign out
      </Button>
    </Group>
  )
}

// The phone's menu has no room for a Sign out button beside the Inbox entry.
export function PhoneSignOut() {
  const sdk = useSiteMessages()
  if (!sdk?.signedIn || VARIANT === 'C') {
    return null
  }
  return <Menu.Item onClick={sdk.signOut}>Sign out</Menu.Item>
}
