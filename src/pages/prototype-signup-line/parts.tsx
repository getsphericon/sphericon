/* oxlint-disable -- PROTOTYPE, thrown away: never merged */
// PROTOTYPE, throwaway: what every variant shares, and what people see of a published line.
import {
  ActionIcon,
  Anchor,
  Button,
  Card,
  Checkbox,
  Group,
  Paper,
  SegmentedControl,
  Stack,
  Switch,
  Table,
  Text,
  Title,
} from '@mantine/core'
import { useHotkeys } from '@mantine/hooks'
import { IconArrowLeft, IconArrowRight } from '@tabler/icons-react'
import { Fragment, useState } from 'react'

import { Icon } from '../../components/Icon.tsx'
import { currentOf, segments } from './state.ts'
import type { Item, Store } from './state.ts'

export function Line({ line }: { line: string }) {
  return segments(line).map((segment, index) =>
    segment.href === undefined ? (
      <Fragment key={index}>{segment.text}</Fragment>
    ) : (
      <Anchor key={index} href={segment.href} target="_blank" rel="noopener" inherit>
        {segment.text}
      </Anchor>
    ),
  )
}

// A line exactly as the sign-up form shows it.
export function AsOnForm({ item, line }: { item: Item; line: string }) {
  return item.kind === 'notice' ? (
    <Text size="sm">
      <Line line={line} />
    </Text>
  ) : (
    <Checkbox label={<Line line={line} />} />
  )
}

export function Versions({ item }: { item: Item }) {
  if (item.versions.length === 0) {
    return (
      <Text size="sm" c="dimmed">
        Nothing published: sign-up does not show this item yet.
      </Text>
    )
  }
  return (
    <Table>
      <Table.Thead>
        <Table.Tr>
          <Table.Th>Version</Table.Th>
          <Table.Th>Line</Table.Th>
          <Table.Th>Published</Table.Th>
        </Table.Tr>
      </Table.Thead>
      <Table.Tbody>
        {item.versions.toReversed().map((version, index) => (
          <Table.Tr key={version.number}>
            <Table.Td>
              {version.number}
              {index === 0 ? (
                <Text size="xs" c="dimmed">
                  current
                </Text>
              ) : null}
            </Table.Td>
            <Table.Td>
              <Line line={version.line} />
            </Table.Td>
            <Table.Td>
              <Text size="sm">{version.at}</Text>
              <Text size="xs" c="dimmed">
                {version.by}
              </Text>
            </Table.Td>
          </Table.Tr>
        ))}
      </Table.Tbody>
    </Table>
  )
}

function SignUpPreview({ store }: { store: Store }) {
  const asked = store.items.filter((item) => currentOf(item))
  const [ticked, setTicked] = useState<Record<string, boolean>>({})
  const [refused, setRefused] = useState(false)
  const [done, setDone] = useState(false)
  return (
    <Card withBorder>
      <Stack gap="sm">
        <Title order={3}>Sign-up form</Title>
        {asked.map((item) => {
          const line = currentOf(item)?.line ?? ''
          return item.kind === 'notice' ? (
            <Text key={item.key} size="sm">
              <Line line={line} />
            </Text>
          ) : (
            <Checkbox
              key={item.key}
              label={<Line line={line} />}
              checked={ticked[item.key] ?? false}
              error={
                refused && item.kind === 'required acceptance' && !ticked[item.key]
                  ? 'Tick this box to sign up'
                  : undefined
              }
              onChange={(event) => {
                setDone(false)
                setTicked({ ...ticked, [item.key]: event.currentTarget.checked })
              }}
            />
          )
        })}
        <Group justify="flex-end">
          {done ? (
            <Text size="sm" c="dimmed">
              Accepted by the server
            </Text>
          ) : null}
          <Button
            onClick={() => {
              const missing = asked.some(
                (item) => item.kind === 'required acceptance' && !ticked[item.key],
              )
              setRefused(missing)
              setDone(!missing)
            }}
          >
            Sign up
          </Button>
        </Group>
      </Stack>
    </Card>
  )
}

// Anna accepted version 1 of personal-data; version 2 is current. Which words stand by the switch?
function AccountSettings({ store }: { store: Store }) {
  const [shown, setShown] = useState('accepted')
  const consents = store.items.filter((item) => item.kind === 'optional consent' && currentOf(item))
  return (
    <Card withBorder>
      <Stack gap="sm">
        <Title order={3}>Anna&apos;s account settings</Title>
        <SegmentedControl
          size="xs"
          value={shown}
          onChange={setShown}
          data={[
            { value: 'accepted', label: 'Q6 yes: the line she accepted' },
            { value: 'current', label: 'Today: the current line' },
          ]}
        />
        {consents.map((item) => {
          const last = store.records.findLast((record) => record.key === item.key)
          const given = last?.decision === 'accepted'
          const current = currentOf(item)
          const accepted = item.versions.find((version) => version.number === last?.version)
          const version = given && shown === 'accepted' ? accepted : current
          return (
            <Switch
              key={item.key}
              checked={given}
              label={<Line line={version?.line ?? ''} />}
              description={
                given
                  ? `Accepted version ${last.version}, the text here is version ${version?.number}`
                  : `Not given, the text here is version ${version?.number}`
              }
              onChange={(event) =>
                store.record({
                  key: item.key,
                  version: (event.currentTarget.checked ? current : version)?.number ?? 1,
                  decision: event.currentTarget.checked ? 'accepted' : 'withdrawn',
                  source: 'account settings',
                })
              }
            />
          )
        })}
      </Stack>
    </Card>
  )
}

function Records({ store }: { store: Store }) {
  return (
    <Card withBorder>
      <Stack gap="xs">
        <Title order={3}>Anna&apos;s Consent records</Title>
        <Table>
          <Table.Tbody>
            {store.records.map((record) => {
              const item = store.items.find((one) => one.key === record.key)
              const version = item?.versions.find((one) => one.number === record.version)
              return (
                <Table.Tr key={record.id}>
                  <Table.Td>
                    <Text size="sm">{record.decision}</Text>
                    <Text size="xs" c="dimmed">
                      {record.source}
                    </Text>
                  </Table.Td>
                  <Table.Td>
                    <Text size="xs" c="dimmed">
                      {record.key}, version {record.version}
                    </Text>
                    <Text size="sm">
                      <Line line={version?.line ?? ''} />
                    </Text>
                  </Table.Td>
                </Table.Tr>
              )
            })}
          </Table.Tbody>
        </Table>
      </Stack>
    </Card>
  )
}

export function WhatPeopleSee({ store }: { store: Store }) {
  return (
    <Stack>
      <SignUpPreview store={store} />
      <AccountSettings store={store} />
      <Records store={store} />
    </Stack>
  )
}

export function PrototypeSwitcher({
  current,
  names,
  onChange,
}: {
  current: string
  names: Record<string, string>
  onChange: (variant: string) => void
}) {
  const keys = Object.keys(names)
  const go = (by: number) => () =>
    onChange(keys[(keys.indexOf(current) + by + keys.length) % keys.length] ?? current)
  useHotkeys([
    ['ArrowLeft', go(-1)],
    ['ArrowRight', go(1)],
  ])
  if (!import.meta.env.DEV) {
    return null
  }
  return (
    <Paper
      pos="fixed"
      bottom={16}
      left="50%"
      bg="dark.9"
      c="white"
      px="md"
      py="xs"
      radius="xl"
      shadow="xl"
      style={{ transform: 'translateX(-50%)', zIndex: 1000 }}
    >
      <Group gap="sm" wrap="nowrap">
        <ActionIcon variant="white" radius="xl" aria-label="Previous variant" onClick={go(-1)}>
          <Icon icon={IconArrowLeft} />
        </ActionIcon>
        <Text size="sm">
          {current} ({names[current]})
        </Text>
        <ActionIcon variant="white" radius="xl" aria-label="Next variant" onClick={go(1)}>
          <Icon icon={IconArrowRight} />
        </ActionIcon>
      </Group>
    </Paper>
  )
}
