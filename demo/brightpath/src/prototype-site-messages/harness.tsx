// PROTOTYPE — throwaway (getsphericon/sphericon#3045). /prototype/site-messages: the operator's
// side (sends, the clock) above two device frames that read one fake server, and the server's state
// below. The bar at the bottom switches the Inbox variant in both frames.
import {
  Badge,
  Button,
  Checkbox,
  Code,
  Group,
  NumberInput,
  Paper,
  SegmentedControl,
  Select,
  Stack,
  Table,
  Text,
  TextInput,
  Title,
} from '@mantine/core'
import { useEffect, useState } from 'react'
import { useSearchParams } from 'react-router'

import { advanceClock, send, snapshot, wipe } from './server.ts'
import type { Device, Draft, Format, Placement, Priority } from './server.ts'

const VARIANTS = [
  { key: 'A', name: 'Bell and popover' },
  { key: 'B', name: 'Messages drawer' },
  { key: 'C', name: 'Account menu and Inbox page' },
]

const OFFER: Draft = {
  title: 'Your cart is waiting: 20% off today',
  body: 'SQL for analysts is still in your cart. Finish enrolling this week and save 20%.',
  buttonLabel: 'Finish enrolling',
  link: '/cart',
  format: 'slide-in',
  placement: 'courses-top',
  inbox: true,
  priority: 'normal',
  excludePaths: ['/cart'],
  endEvents: ['purchase'],
  expiryDays: 7,
}

const ANNOUNCEMENT: Draft = {
  title: 'New course: Python for everyone',
  body: 'From your first script to a tool your team uses. Twelve lessons, start any time.',
  buttonLabel: 'See the course',
  link: '/',
  format: null,
  placement: 'courses-top',
  inbox: true,
  priority: 'low',
  excludePaths: [],
  endEvents: [],
  expiryDays: 365,
}

function SendForm() {
  const [draft, setDraft] = useState<Draft>(OFFER)
  const set = (change: Partial<Draft>) => setDraft((current) => ({ ...current, ...change }))
  return (
    <Paper withBorder p="sm">
      <Stack gap="xs">
        <Group gap="xs">
          <Text fw={700}>Send a Site message</Text>
          <Button size="compact-xs" variant="light" onClick={() => setDraft(OFFER)}>
            Cart offer
          </Button>
          <Button size="compact-xs" variant="light" onClick={() => setDraft(ANNOUNCEMENT)}>
            Announcement
          </Button>
        </Group>
        <Group gap="xs" align="flex-end" wrap="wrap">
          <TextInput label="Title" w={300} value={draft.title} onChange={(e) => set({ title: e.currentTarget.value })} />
          <Select
            label="Display"
            w={130}
            data={['none', 'popup', 'slide-in', 'bar', 'embedded']}
            value={draft.format ?? 'none'}
            onChange={(value) => set({ format: value === 'none' || !value ? null : (value as Format) })}
          />
          <Select
            label="Placement"
            w={130}
            disabled={draft.format !== 'embedded'}
            data={['courses-top', 'cart-top']}
            value={draft.placement}
            onChange={(value) => set({ placement: (value ?? 'courses-top') as Placement })}
          />
          <Select
            label="On-site priority"
            w={120}
            data={['high', 'normal', 'low']}
            value={draft.priority}
            onChange={(value) => set({ priority: (value ?? 'normal') as Priority })}
          />
          <NumberInput label="Expiry (days)" w={110} min={1} max={365} value={draft.expiryDays} onChange={(value) => set({ expiryDays: Number(value) || 1 })} />
          <Stack gap={4}>
            <Checkbox label="Inbox item" checked={draft.inbox} onChange={(e) => set({ inbox: e.currentTarget.checked })} />
            <Checkbox
              label="Page rules: not on /cart"
              checked={draft.excludePaths.includes('/cart')}
              onChange={(e) => set({ excludePaths: e.currentTarget.checked ? ['/cart'] : [] })}
            />
            <Checkbox
              label="End event: purchase"
              checked={draft.endEvents.includes('purchase')}
              onChange={(e) => set({ endEvents: e.currentTarget.checked ? ['purchase'] : [] })}
            />
          </Stack>
          <Button onClick={() => send(draft)} disabled={!draft.format && !draft.inbox}>
            Send to Maya
          </Button>
        </Group>
      </Stack>
    </Paper>
  )
}

function DeviceFrame({ device, variant, width }: { device: Device; variant: string; width: number }) {
  const [generation, setGeneration] = useState(0)
  const [lastRead, setLastRead] = useState<number | null>(null)
  const [note, setNote] = useState('')
  const [now, setNow] = useState(Date.now())
  useEffect(() => {
    const onMessage = (event: MessageEvent<{ type?: string; device?: Device; at?: number }>) => {
      if (event.data.device !== device) {
        return
      }
      if (event.data.type === 'proto-read' && event.data.at) {
        setLastRead(event.data.at)
        setNote('read')
      }
      if (event.data.type === 'proto-skip') {
        setNote('< 1 min: no read')
      }
    }
    window.addEventListener('message', onMessage)
    const tick = window.setInterval(() => setNow(Date.now()), 1000)
    return () => {
      window.removeEventListener('message', onMessage)
      window.clearInterval(tick)
    }
  }, [device])
  const id = `frame-${device}`
  return (
    <Stack gap={4}>
      <Group gap="xs" justify="space-between" w={width} wrap="nowrap">
        <Text fw={700} tt="capitalize">
          {device}
        </Text>
        <Group gap={4} wrap="nowrap">
          <Text size="xs" c="dimmed">
            {lastRead ? `read ${Math.round((now - lastRead) / 1000)}s ago` : 'no read yet'}
            {note && note !== 'read' ? ` · ${note}` : ''}
          </Text>
          <Button
            size="compact-xs"
            variant="default"
            onClick={() => {
              const frame = document.getElementById(id) as HTMLIFrameElement | null
              frame?.contentWindow?.postMessage({ type: 'proto-return' }, '*')
            }}
          >
            Return to tab
          </Button>
          <Button size="compact-xs" variant="default" onClick={() => setGeneration((g) => g + 1)}>
            New visit
          </Button>
        </Group>
      </Group>
      <iframe
        id={id}
        key={`${variant}-${generation}`}
        title={`Brightpath on a ${device}`}
        src={`/?proto=${device}&variant=${variant}`}
        width={width}
        height={760}
        style={{ border: '1px solid #ccc', borderRadius: device === 'phone' ? 24 : 6, background: 'white' }}
      />
    </Stack>
  )
}

function ServerState() {
  const [state, setState] = useState(snapshot)
  useEffect(() => {
    const tick = window.setInterval(() => setState(snapshot()), 500)
    return () => window.clearInterval(tick)
  }, [])
  return (
    <Paper withBorder p="sm">
      <Group justify="space-between">
        <Text fw={700}>Server state (the one state for every device, ADR 0322)</Text>
        <Text size="sm">
          Server clock: <Code>{new Date(state.now).toLocaleString()}</Code> · Laptop{' '}
          {state.signedIn.laptop ? 'signed in' : 'signed out'} · Phone {state.signedIn.phone ? 'signed in' : 'signed out'}
        </Text>
      </Group>
      <Table fz="xs" striped>
        <Table.Thead>
          <Table.Tr>
            <Table.Th>id</Table.Th>
            <Table.Th>Title</Table.Th>
            <Table.Th>Display</Table.Th>
            <Table.Th>Priority</Table.Th>
            <Table.Th>Display state</Table.Th>
            <Table.Th>Inbox</Table.Th>
            <Table.Th>Shown in visit</Table.Th>
            <Table.Th>Expires</Table.Th>
            <Table.Th>Ended</Table.Th>
          </Table.Tr>
        </Table.Thead>
        <Table.Tbody>
          {state.messages.map((message) => (
            <Table.Tr key={message.id} opacity={message.ended ? 0.5 : 1}>
              <Table.Td>{message.id}</Table.Td>
              <Table.Td>{message.title}</Table.Td>
              <Table.Td>
                {message.format ?? '—'}
                {message.format === 'embedded' ? ` (${message.placement})` : ''}
                {message.excludePaths.length ? ` not ${message.excludePaths.join(',')}` : ''}
              </Table.Td>
              <Table.Td>{message.priority}</Table.Td>
              <Table.Td>{message.format ? message.display : '—'}</Table.Td>
              <Table.Td>{message.inbox ? (message.read ? 'read' : 'unread') : '—'}</Table.Td>
              <Table.Td>
                {Object.entries(message.lastShownVisit)
                  .map(([device, visit]) => `${device}:${visit}`)
                  .join(' ') || '—'}
              </Table.Td>
              <Table.Td>{new Date(message.expiresAt).toLocaleDateString()}</Table.Td>
              <Table.Td>{message.ended ? <Badge size="xs" color="gray">{message.ended}</Badge> : '—'}</Table.Td>
            </Table.Tr>
          ))}
        </Table.Tbody>
      </Table>
      <Text fw={700} size="sm" mt="sm">
        Log
      </Text>
      <Stack gap={0}>
        {state.log.map((line, index) => (
          <Text key={index} size="xs" ff="monospace">
            {line}
          </Text>
        ))}
      </Stack>
    </Paper>
  )
}

function VariantSwitcher({ current, onChange }: { current: string; onChange: (key: string) => void }) {
  const index = VARIANTS.findIndex((variant) => variant.key === current)
  const step = (delta: number) => onChange(VARIANTS[(index + delta + VARIANTS.length) % VARIANTS.length]!.key)
  useEffect(() => {
    const onKey = (event: KeyboardEvent) => {
      const target = event.target as HTMLElement
      if (target.closest('input, textarea, [contenteditable]')) {
        return
      }
      if (event.key === 'ArrowLeft') step(-1)
      if (event.key === 'ArrowRight') step(1)
    }
    window.addEventListener('keydown', onKey)
    return () => window.removeEventListener('keydown', onKey)
  })
  return (
    <Paper
      shadow="xl"
      radius="xl"
      px="md"
      py={6}
      bg="dark.8"
      c="white"
      style={{ position: 'fixed', bottom: 16, left: 16, zIndex: 1000 }}
    >
      <Group gap="sm">
        <Button size="compact-sm" variant="subtle" color="gray.0" onClick={() => step(-1)} aria-label="Previous variant">
          ←
        </Button>
        <Text size="sm">
          Inbox {current} ({VARIANTS[index]?.name})
        </Text>
        <Button size="compact-sm" variant="subtle" color="gray.0" onClick={() => step(1)} aria-label="Next variant">
          →
        </Button>
      </Group>
    </Paper>
  )
}

export function SiteMessagesHarness() {
  const [params, setParams] = useSearchParams()
  const variant = params.get('variant') ?? 'A'
  const [laptopWidth, setLaptopWidth] = useState('1024')
  const [resetKey, setResetKey] = useState(0)
  return (
    <Stack p="md" pb={80} key={resetKey}>
      <Group justify="space-between">
        <Title order={2}>PROTOTYPE · Site messages on Brightpath (#3045)</Title>
        <Group gap="xs">
          <Button variant="default" size="xs" onClick={() => advanceClock(1)}>
            Server clock +1 day
          </Button>
          <Button variant="default" size="xs" onClick={() => advanceClock(8)}>
            +8 days
          </Button>
          <SegmentedControl size="xs" data={['1024', '1280']} value={laptopWidth} onChange={setLaptopWidth} />
          <Button
            color="red"
            variant="light"
            size="xs"
            onClick={() => {
              wipe()
              setResetKey((k) => k + 1)
            }}
          >
            Wipe everything
          </Button>
        </Group>
      </Group>
      <Text size="sm" c="dimmed">
        A device reads only on a page view: its load, a navigation in the site, a New visit, or a Return to tab more
        than a minute after its last read (ADR 0329). A send does not appear until then.
      </Text>
      <SendForm />
      <Group align="flex-start" gap="lg" wrap="nowrap" style={{ overflowX: 'auto' }}>
        <DeviceFrame device="laptop" variant={variant} width={Number(laptopWidth)} />
        <DeviceFrame device="phone" variant={variant} width={390} />
      </Group>
      <ServerState />
      <VariantSwitcher current={variant} onChange={(key) => setParams({ variant: key }, { replace: true })} />
    </Stack>
  )
}
