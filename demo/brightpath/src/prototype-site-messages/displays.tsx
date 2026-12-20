// PROTOTYPE — throwaway (getsphericon/sphericon#3045). The four Display Formats (ADR 0328) and the
// opt-out every Site message carries (ADR 0323).
import { Anchor, Button, CloseButton, Group, Modal, Paper, Stack, Text, Title } from '@mantine/core'
import type { KeyboardEvent } from 'react'

import { useSiteMessages } from './sdk.tsx'
import type { Placement, SiteMessage } from './server.ts'

export function OptOutLink() {
  const sdk = useSiteMessages()
  return (
    <Anchor component="button" type="button" size="xs" c="dimmed" onClick={() => sdk?.openOptOut()}>
      Stop these messages
    </Anchor>
  )
}

function Content({ message }: { message: SiteMessage }) {
  const sdk = useSiteMessages()
  if (!sdk) {
    return null
  }
  return (
    <Stack gap="xs">
      <Text fw={700}>{message.title}</Text>
      <Text size="sm">{message.body}</Text>
      <Group justify="space-between" align="center">
        <Button size="xs" onClick={() => sdk.clickDisplay(message)}>
          {message.buttonLabel}
        </Button>
        <OptOutLink />
      </Group>
    </Stack>
  )
}

// A slide-in, a bar and an embedded Display take no focus, are a status, and close by Escape while
// focus is inside (ADR 0328).
function closeOnEscape(close: () => void) {
  return (event: KeyboardEvent) => {
    if (event.key === 'Escape') {
      close()
    }
  }
}

export function Overlays() {
  const sdk = useSiteMessages()
  if (!sdk) {
    return null
  }
  const { overlay, bar } = sdk
  return (
    <>
      {overlay?.format === 'popup' && (
        // A modal dialog: focus moves in, Tab stays inside, Escape and a click outside close it.
        <Modal opened onClose={() => sdk.closeDisplay(overlay)} title="From Brightpath" centered>
          <Content message={overlay} />
        </Modal>
      )}
      {overlay?.format === 'slide-in' && (
        <Paper
          role="status"
          shadow="lg"
          withBorder
          p="md"
          onKeyDown={closeOnEscape(() => sdk.closeDisplay(overlay))}
          style={{
            position: 'fixed',
            right: 16,
            bottom: 16,
            width: 'min(340px, calc(100vw - 32px))',
            zIndex: 300,
          }}
        >
          <CloseButton
            aria-label="Close message"
            onClick={() => sdk.closeDisplay(overlay)}
            style={{ position: 'absolute', top: 8, right: 8 }}
          />
          <Content message={overlay} />
        </Paper>
      )}
      {bar && (
        <Paper
          role="status"
          shadow="sm"
          p="xs"
          bg="var(--mantine-color-indigo-light)"
          onKeyDown={closeOnEscape(() => sdk.closeDisplay(bar))}
          style={{ position: 'fixed', top: 60, left: 0, right: 0, zIndex: 150, borderRadius: 0 }}
        >
          <Group justify="center" gap="sm" wrap="wrap" pr={36}>
            <Text size="sm" fw={700}>
              {bar.title}
            </Text>
            <Text size="sm" visibleFrom="sm">
              {bar.body}
            </Text>
            <Button size="compact-xs" onClick={() => sdk.clickDisplay(bar)}>
              {bar.buttonLabel}
            </Button>
            <OptOutLink />
          </Group>
          <CloseButton
            aria-label="Close message"
            onClick={() => sdk.closeDisplay(bar)}
            style={{ position: 'absolute', top: 6, right: 8 }}
          />
        </Paper>
      )}
      <OptOutPage />
    </>
  )
}

// A Placement the site puts on a page; an embedded Display fills it (ADR 0328).
export function SitePlacement({ name }: { name: Placement }) {
  const sdk = useSiteMessages()
  const message = sdk?.embedded(name)
  if (!sdk || !message) {
    return null
  }
  return (
    <Paper
      role="status"
      withBorder
      p="md"
      mb="md"
      bg="var(--mantine-color-yellow-light)"
      pos="relative"
      onKeyDown={closeOnEscape(() => sdk.closeDisplay(message))}
    >
      <CloseButton
        aria-label="Close message"
        onClick={() => sdk.closeDisplay(message)}
        style={{ position: 'absolute', top: 8, right: 8 }}
      />
      <Content message={message} />
    </Paper>
  )
}

// Stands in for the Preference page of (`site`, Contact): not what is being prototyped.
function OptOutPage() {
  const sdk = useSiteMessages()
  if (!sdk) {
    return null
  }
  return (
    <Modal opened={sdk.optOutOpen} onClose={sdk.closeOptOut} title="Preference page (stand-in)">
      <Stack>
        <Title order={4}>Messages on brightpath.example</Title>
        <Text size="sm">
          Stop offers and news from Brightpath on this site. Email is not affected.
        </Text>
        <Group>
          <Button color="red" onClick={sdk.confirmOptOut}>
            Unsubscribe
          </Button>
          <Button variant="default" onClick={sdk.closeOptOut}>
            Keep them
          </Button>
        </Group>
      </Stack>
    </Modal>
  )
}
