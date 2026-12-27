/* oxlint-disable -- PROTOTYPE, thrown away: never merged */
// PROTOTYPE, throwaway: three ways for a Staff member to write a Sign-up line (sphericon#4065).
import {
  ActionIcon,
  Badge,
  Button,
  Card,
  Collapse,
  Group,
  Stack,
  Table,
  Text,
  TextInput,
  Textarea,
  Title,
} from '@mantine/core'
import { IconPencil, IconPlus, IconTrash } from '@tabler/icons-react'
import { useState } from 'react'

import { Icon } from '../../components/Icon.tsx'
import { AsOnForm, Line, Versions } from './parts.tsx'
import { currentOf, refusal, segments } from './state.ts'
import type { Item, Store } from './state.ts'

const HINT =
  'Text with links: [Terms of service](https://example.com/terms/2026-12-27). Link to an address that carries a date and is never edited.'

// A: a list named by key, and one field with a live preview. No draft: Publish is the only save.
export function VariantA({ store }: { store: Store }) {
  const [key, setKey] = useState('terms')
  const item = store.items.find((one) => one.key === key)
  return (
    <Stack>
      <Table highlightOnHover withTableBorder>
        <Table.Thead>
          <Table.Tr>
            <Table.Th>Key</Table.Th>
            <Table.Th>Line</Table.Th>
            <Table.Th>Kind</Table.Th>
            <Table.Th>Version</Table.Th>
          </Table.Tr>
        </Table.Thead>
        <Table.Tbody>
          {store.items.map((one) => {
            const current = currentOf(one)
            return (
              <Table.Tr
                key={one.key}
                onClick={() => setKey(one.key)}
                bg={one.key === key ? 'var(--mantine-primary-color-light)' : undefined}
                style={{ cursor: 'pointer' }}
              >
                <Table.Td>{one.key}</Table.Td>
                <Table.Td>
                  <Text size="sm" lineClamp={1} c={current ? undefined : 'dimmed'}>
                    {current
                      ? segments(current.line)
                          .map((segment) => segment.text)
                          .join('')
                      : 'Not published'}
                  </Text>
                </Table.Td>
                <Table.Td>{one.kind}</Table.Td>
                <Table.Td>{current?.number}</Table.Td>
              </Table.Tr>
            )
          })}
        </Table.Tbody>
      </Table>
      {item ? <LinePage key={item.key} item={item} store={store} /> : null}
    </Stack>
  )
}

function LinePage({ item, store }: { item: Item; store: Store }) {
  const [line, setLine] = useState(currentOf(item)?.line ?? '')
  const same = line.trim() === currentOf(item)?.line
  const error = refusal(line)
  return (
    <Card withBorder>
      <Stack>
        <Group gap="xs">
          <Title order={2}>{item.key}</Title>
          <Badge variant="light" color="gray">
            {item.kind}
          </Badge>
        </Group>
        <Textarea
          label="Line"
          description={HINT}
          autosize
          minRows={2}
          value={line}
          error={line === '' ? null : error}
          onChange={(event) => setLine(event.currentTarget.value)}
        />
        <Card withBorder bg="var(--mantine-color-default-hover)">
          <Text size="xs" c="dimmed" mb="xs">
            As on the sign-up form
          </Text>
          <AsOnForm item={item} line={line} />
        </Card>
        <Group justify="flex-end">
          <Button disabled={same || error !== null} onClick={() => store.publish(item.key, line)}>
            Publish version {item.versions.length + 1}
          </Button>
        </Group>
        <Versions item={item} />
      </Stack>
    </Card>
  )
}

// B: no list and no item page. The sign-up form itself is the screen, each line edited in place.
export function VariantB({ store }: { store: Store }) {
  return (
    <Card withBorder padding="xl">
      <Stack gap="lg">
        <Text c="dimmed" size="sm">
          This is your sign-up form. Click the pencil to change a line.
        </Text>
        <TextInput label="Email" disabled placeholder="anna@example.com" />
        {store.items.map((item) => (
          <LineInPlace key={item.key} item={item} store={store} />
        ))}
        <Group justify="flex-end">
          <Button disabled>Sign up</Button>
        </Group>
      </Stack>
    </Card>
  )
}

function LineInPlace({ item, store }: { item: Item; store: Store }) {
  const current = currentOf(item)
  const [editing, setEditing] = useState(false)
  const [history, setHistory] = useState(false)
  const [line, setLine] = useState(current?.line ?? '')
  const error = refusal(line)

  if (editing) {
    return (
      <Card withBorder shadow="sm">
        <Stack gap="sm">
          <AsOnForm item={item} line={line} />
          <Textarea
            aria-label="Line"
            description={HINT}
            autosize
            autoFocus
            value={line}
            error={line === '' ? null : error}
            onChange={(event) => setLine(event.currentTarget.value)}
          />
          <Group justify="space-between">
            <Button variant="subtle" size="compact-sm" onClick={() => setHistory(!history)}>
              Versions ({item.versions.length})
            </Button>
            <Group gap="xs">
              <Button
                variant="default"
                onClick={() => {
                  setLine(current?.line ?? '')
                  setEditing(false)
                }}
              >
                Cancel
              </Button>
              <Button
                disabled={error !== null || line.trim() === current?.line}
                onClick={() => {
                  store.publish(item.key, line)
                  setEditing(false)
                }}
              >
                Publish
              </Button>
            </Group>
          </Group>
          {history ? <Versions item={item} /> : null}
        </Stack>
      </Card>
    )
  }
  return (
    <Group justify="space-between" wrap="nowrap" align="flex-start">
      <Stack gap={2}>
        {current ? (
          <AsOnForm item={item} line={current.line} />
        ) : (
          <Text size="sm" c="dimmed">
            Not published: people do not see this item
          </Text>
        )}
        <Text size="xs" c="dimmed">
          {item.key}, {item.kind}
          {current ? `, version ${current.number}` : ''}
        </Text>
      </Stack>
      <ActionIcon variant="subtle" aria-label="Edit the line" onClick={() => setEditing(true)}>
        <Icon icon={IconPencil} />
      </ActionIcon>
    </Group>
  )
}

// C: a short Staff-only name, plain text with a table of links, and a saved draft before Publish.
export function VariantC({ store }: { store: Store }) {
  const [open, setOpen] = useState<string | null>('personal-data')
  return (
    <Stack gap="xs">
      {store.items.map((item) => (
        <Card key={item.key} withBorder>
          <Group
            justify="space-between"
            onClick={() => setOpen(open === item.key ? null : item.key)}
            style={{ cursor: 'pointer' }}
          >
            <Group gap="xs">
              <Title order={3}>{item.name}</Title>
              <Text size="sm" c="dimmed">
                {item.kind}
              </Text>
            </Group>
            <Group gap="xs">
              {item.draft !== '' && item.draft !== currentOf(item)?.line ? (
                <Badge color="yellow" variant="light">
                  Draft
                </Badge>
              ) : null}
              <Badge color={currentOf(item) ? 'green' : 'gray'} variant="light">
                {currentOf(item) ? `Version ${currentOf(item)?.number}` : 'Not published'}
              </Badge>
            </Group>
          </Group>
          <Collapse expanded={open === item.key}>
            <LineWithLinkRows item={item} store={store} />
          </Collapse>
        </Card>
      ))}
    </Stack>
  )
}

interface LinkRow {
  phrase: string
  href: string
}

function LineWithLinkRows({ item, store }: { item: Item; store: Store }) {
  const parts = segments(item.draft)
  const [text, setText] = useState(parts.map((part) => part.text).join(''))
  const [links, setLinks] = useState<LinkRow[]>(
    parts.flatMap((part) =>
      part.href === undefined ? [] : [{ phrase: part.text, href: part.href }],
    ),
  )
  const lost = links.find((link) => link.phrase === '' || !text.includes(link.phrase))
  const line = links.reduce(
    (all, link) =>
      link.phrase === '' ? all : all.replace(link.phrase, `[${link.phrase}](${link.href})`),
    text,
  )
  const error = lost
    ? `The text has no words "${lost.phrase}" for a link to stand on`
    : refusal(line)
  const unsaved = line !== item.draft
  const change = (index: number, link: LinkRow) => setLinks(links.with(index, link))

  return (
    <Stack mt="md">
      <TextInput
        label="Name"
        description="Only Staff see it"
        value={item.name}
        onChange={(event) => store.rename(item.key, event.currentTarget.value)}
      />
      <TextInput
        label="Text"
        value={text}
        onChange={(event) => setText(event.currentTarget.value)}
      />
      {links.map((link, index) => (
        <Group key={index} align="flex-end" wrap="nowrap">
          <TextInput
            label="Words that become a link"
            value={link.phrase}
            onChange={(event) => change(index, { ...link, phrase: event.currentTarget.value })}
          />
          <TextInput
            label="Address"
            flex={1}
            value={link.href}
            onChange={(event) => change(index, { ...link, href: event.currentTarget.value })}
          />
          <ActionIcon
            variant="subtle"
            size="lg"
            aria-label="Remove the link"
            onClick={() => setLinks(links.toSpliced(index, 1))}
          >
            <Icon icon={IconTrash} />
          </ActionIcon>
        </Group>
      ))}
      <Group>
        <Button
          variant="subtle"
          size="compact-sm"
          leftSection={<Icon icon={IconPlus} />}
          onClick={() => setLinks([...links, { phrase: '', href: 'https://' }])}
        >
          Add a link
        </Button>
      </Group>
      <Card withBorder>
        <Text size="sm">
          <Line line={line} />
        </Text>
        {error && text !== '' ? (
          <Text size="sm" c="red" mt="xs">
            {error}
          </Text>
        ) : null}
      </Card>
      <Group justify="flex-end">
        <Button
          variant="default"
          disabled={!unsaved || error !== null}
          onClick={() => store.saveDraft(item.key, line)}
        >
          Save draft
        </Button>
        <Button
          disabled={unsaved || error !== null || item.draft === currentOf(item)?.line}
          onClick={() => store.publish(item.key, item.draft)}
        >
          Publish
        </Button>
      </Group>
      <Versions item={item} />
    </Stack>
  )
}
