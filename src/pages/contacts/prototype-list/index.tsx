// PROTOTYPE, never merged. The question: what does the Contacts list show of its Channels once
// there are seven, how is it filtered by them, and how are rows selected and acted on?
// Today's design with seven Channels and three answers, by ?variant=now|a|b|c on /contacts.
import {
  ActionBar,
  Badge,
  Button,
  Group,
  HoverCard,
  SegmentedControl,
  Stack,
  Tabs,
  Text,
  ThemeIcon,
  Tooltip,
} from '@mantine/core'
import { DataGrid } from '@mantine/data-grid'
import { useState } from 'react'

import { Icon } from '../../../components/Icon.tsx'
import type { ChannelState } from '../../../generated/site-orval/models.ts'
import { Route as contactsRoute } from '../../../routes/workspaces/$workspaceId/contacts.tsx'
import { channelOf, CHANNELS, matches, stateOf, STATES } from './data.ts'
import type { ChannelFilterValue, ProtoChannel, ProtoContact } from './data.ts'
import { BulkActions, ChannelChip, CheckChip, PrototypeSwitcher, ProtoPage } from './parts.tsx'
import { useProtoContacts } from './useProtoContacts.ts'

function ChannelIcon({ contact, channel }: { contact: ProtoContact; channel: ProtoChannel }) {
  const state = contact.states[channel]
  const name = `${channelOf(channel).label}: ${stateOf(state).label}`
  return (
    <Tooltip label={name}>
      <ThemeIcon
        variant="transparent"
        size="sm"
        aria-label={name}
        {...(state === 'none' ? { c: 'dimmed', opacity: 0.4 } : { color: stateOf(state).color })}
      >
        <Icon icon={channelOf(channel).icon} />
      </ThemeIcon>
    </Tooltip>
  )
}

// Today's design as it would be: an icon and a filter for every Channel, no selection.
function VariantNow({ contacts }: { contacts: ProtoContact[] }) {
  const [filters, setFilters] = useState<Partial<Record<ProtoChannel, ChannelState[]>>>({})
  const shown = contacts.filter((contact) =>
    CHANNELS.every(({ id }) => matches(contact, { channel: id, states: filters[id] ?? [] })),
  )
  return (
    <ProtoPage
      contacts={shown}
      onReset={JSON.stringify(filters)}
      filters={CHANNELS.map((channel) => (
        <CheckChip
          key={channel.id}
          label={`${channel.label} state`}
          options={STATES.map((state) => ({ value: state.id, label: state.label }))}
          value={filters[channel.id] ?? []}
          onChange={(next) => setFilters({ ...filters, [channel.id]: next })}
        />
      ))}
      channelColumns={[
        {
          id: 'channels',
          header: 'Channels',
          size: 230,
          cell: ({ row }) => (
            <Group gap={4} wrap="nowrap">
              {CHANNELS.map(({ id }) => (
                <ChannelIcon key={id} contact={row.original} channel={id} />
              ))}
            </Group>
          ),
        },
      ]}
    />
  )
}

// A: only the Channels the person has. One filter. The action bar floats at the bottom of the
// screen, so the filters stay in sight, and the selection can grow from the page to everything the filters match.
function VariantA({ contacts }: { contacts: ProtoContact[] }) {
  const [filter, setFilter] = useState<ChannelFilterValue | null>(null)
  return (
    <ProtoPage
      exportInBar
      contacts={contacts.filter((contact) => matches(contact, filter))}
      onReset={JSON.stringify(filter)}
      filters={<ChannelChip value={filter} onChange={setFilter} />}
      channelColumns={[
        {
          id: 'channels',
          header: 'Channels',
          cell: ({ row }) => {
            const has = CHANNELS.filter(({ id }) => row.original.states[id] !== 'none')
            return has.length === 0 ? (
              '-'
            ) : (
              <Group gap={4} wrap="nowrap">
                {has.map(({ id }) => (
                  <ChannelIcon key={id} contact={row.original} channel={id} />
                ))}
              </Group>
            )
          },
        },
      ]}
      selectionBar={({ picked, matching, pageCount, pickAll, clear }) => (
        <ActionBar
          opened={picked.length > 0}
          onClose={clear}
          shadow="md"
          aria-label="Actions on the selected contacts"
          announcement={`${picked.length} selected`}
        >
          <Text size="sm">{`${picked.length} selected`}</Text>
          {picked.length === pageCount && matching.length > pageCount ? (
            <Button variant="subtle" size="compact-sm" onClick={pickAll}>
              {`Select all ${matching.length}`}
            </Button>
          ) : null}
          <ActionBar.Divider />
          <BulkActions picked={picked} clear={clear} size="compact-sm" />
          <ActionBar.CloseButton />
        </ActionBar>
      )}
    />
  )
}

// B: words. The row says on how many Channels the person can be written to and names only what
// stands in the way; the rest is in a card on hover. The bar floats at the bottom of the screen, so the filters
// stay in sight while rows are picked. The page's rows only.
function VariantB({ contacts }: { contacts: ProtoContact[] }) {
  const [filter, setFilter] = useState<ChannelFilterValue | null>(null)
  return (
    <ProtoPage
      contacts={contacts.filter((contact) => matches(contact, filter))}
      onReset={JSON.stringify(filter)}
      filters={<ChannelChip value={filter} onChange={setFilter} />}
      channelColumns={[
        {
          id: 'reach',
          header: 'Can receive on',
          size: 340,
          cell: ({ row }) => {
            const { states } = row.original
            const open = CHANNELS.filter(({ id }) => states[id] === 'may_receive')
            const stopped = CHANNELS.filter(
              ({ id }) => states[id] !== 'may_receive' && states[id] !== 'none',
            )
            const names = open.slice(0, 2).map(({ label }) => label)
            const more = open.length - names.length
            return (
              <HoverCard openDelay={200}>
                <HoverCard.Target>
                  <Group gap="xs" wrap="nowrap" w="fit-content">
                    <Text size="sm" {...(open.length === 0 && { c: 'dimmed' })}>
                      {open.length === 0 ? 'Nothing' : names.join(', ')}
                      {more > 0 ? ` +${more}` : ''}
                    </Text>
                    {stopped.slice(0, 1).map(({ id, label }) => (
                      <Badge key={id} variant="light" color={stateOf(states[id]).color}>
                        {label}: {stateOf(states[id]).label}
                      </Badge>
                    ))}
                    {stopped.length > 1 ? (
                      <Text size="xs" c="dimmed">
                        {`+${stopped.length - 1}`}
                      </Text>
                    ) : null}
                  </Group>
                </HoverCard.Target>
                <HoverCard.Dropdown>
                  <Stack gap={6}>
                    {CHANNELS.map(({ id, label }) => (
                      <Group key={id} justify="space-between" gap="xl">
                        <Group gap="xs">
                          <ChannelIcon contact={row.original} channel={id} />
                          <Text size="sm">{label}</Text>
                        </Group>
                        <Text size="sm" {...(states[id] === 'none' && { c: 'dimmed' })}>
                          {stateOf(states[id]).label}
                        </Text>
                      </Group>
                    ))}
                  </Stack>
                </HoverCard.Dropdown>
              </HoverCard>
            )
          },
        },
      ]}
      selectionBar={({ picked, clear }) => (
        <ActionBar
          opened={picked.length > 0}
          onClose={clear}
          shadow="md"
          aria-label="Actions on the selected contacts"
          announcement={`${picked.length} selected`}
        >
          <Text size="sm">{`${picked.length} selected`}</Text>
          <ActionBar.Divider />
          <BulkActions picked={picked} clear={clear} size="compact-sm" />
          <ActionBar.CloseButton />
        </ActionBar>
      )}
    />
  )
}

// C: one Channel at a time. The tabs pick it, the control under them has its states with their
// counts, and the column says the state in words. The list is read as "my email audience".
function VariantC({ contacts }: { contacts: ProtoContact[] }) {
  const [channel, setChannel] = useState<ProtoChannel>('email')
  const [state, setState] = useState<ChannelState | null>(null)
  const { label } = channelOf(channel)
  return (
    <ProtoPage
      contacts={contacts.filter((contact) =>
        matches(contact, state ? { channel, states: [state] } : null),
      )}
      onReset={`${channel}${state}`}
      filters={null}
      above={
        <Stack gap="sm">
          <Tabs
            value={channel}
            onChange={(next) => {
              setChannel(CHANNELS.find((item) => item.id === next)?.id ?? 'email')
              setState(null)
            }}
          >
            <Tabs.List>
              {CHANNELS.map((item) => (
                <Tabs.Tab key={item.id} value={item.id} leftSection={<Icon icon={item.icon} />}>
                  {item.label}
                </Tabs.Tab>
              ))}
            </Tabs.List>
          </Tabs>
          <SegmentedControl
            aria-label={`${label} state`}
            w="fit-content"
            value={state ?? 'all'}
            onChange={(next) => setState(next === 'all' ? null : next)}
            data={[
              { value: 'all', label: `Everyone ${contacts.length}` },
              ...STATES.map((item) => ({
                value: item.id,
                label: `${item.label} ${contacts.filter((contact) => contact.states[channel] === item.id).length}`,
              })),
            ]}
          />
        </Stack>
      }
      channelColumns={[
        {
          id: 'state',
          header: label,
          size: 190,
          cell: ({ row }) => {
            const own = row.original.states[channel]
            return own === 'none' ? (
              <Text size="sm" c="dimmed">
                {'No destination'}
              </Text>
            ) : (
              <Badge variant="light" color={stateOf(own).color}>
                {stateOf(own).label}
              </Badge>
            )
          },
        },
      ]}
      selectionBar={({ picked, clear }) => (
        <DataGrid.SelectionBar>
          <BulkActions picked={picked} clear={clear} />
        </DataGrid.SelectionBar>
      )}
    />
  )
}

const VARIANTS = [
  { key: 'now', name: "Today's design, seven channels", View: VariantNow },
  { key: 'a', name: "Only the person's channels", View: VariantA },
  { key: 'b', name: 'Reach in words', View: VariantB },
  { key: 'c', name: 'One channel at a time', View: VariantC },
] as const

export function PrototypeContactsList() {
  const { variant = 'a' } = contactsRoute.useSearch()
  const navigate = contactsRoute.useNavigate()
  const contacts = useProtoContacts()
  const { View } = VARIANTS.find((item) => item.key === variant) ?? VARIANTS[1]
  return (
    <>
      <View key={variant} contacts={contacts} />
      <PrototypeSwitcher
        variants={VARIANTS.map(({ key, name }) => ({ key, name }))}
        current={variant}
        onChange={(key) =>
          void navigate({
            search: (prev) => ({ ...prev, variant: key }),
            replace: true,
          })
        }
      />
    </>
  )
}
