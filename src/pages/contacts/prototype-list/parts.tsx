// PROTOTYPE, never merged. What every variant shares: the filter chips, the stubbed bulk actions,
// the page around the table and the switcher.
import {
  ActionIcon,
  Affix,
  Button,
  Checkbox,
  Group,
  Menu,
  Paper,
  ScrollArea,
  Select,
  Stack,
  Text,
} from '@mantine/core'
import { DataGrid } from '@mantine/data-grid'
import type { DataGridColumnDef } from '@mantine/data-grid'
import { useHotkeys } from '@mantine/hooks'
import {
  IconArrowLeft,
  IconArrowRight,
  IconDownload,
  IconEye,
  IconPencil,
  IconTag,
  IconTagOff,
  IconTrash,
  IconUpload,
} from '@tabler/icons-react'
import { Outlet } from '@tanstack/react-router'
import { functionalUpdate } from '@tanstack/react-table'
import type { RowSelectionState } from '@tanstack/react-table'
import { uniq } from 'es-toolkit'
import { useState } from 'react'
import type { ReactNode } from 'react'

import { ContactCell } from '../../../components/ContactCell.tsx'
import { CountryFlag } from '../../../components/CountryFlag.tsx'
import { DataTable } from '../../../components/DataTable.tsx'
import { Icon } from '../../../components/Icon.tsx'
import { AddSplitButton, PageHeader } from '../../../components/PageHeader.tsx'
import { RelativeTime } from '../../../components/RelativeTime.tsx'
import { MenuItemLink } from '../../../components/RouterLink.tsx'
import { RowActionsMenu } from '../../../components/RowActionsMenu.tsx'
import { TableToolbarAction } from '../../../components/TableRefresh.tsx'
import { useConfirmation } from '../../../hooks/useConfirmation.tsx'
import { useNotify } from '../../../hooks/useNotify.ts'
import { Route as contactsRoute } from '../../../routes/workspaces/$workspaceId/contacts.tsx'
import { Route as newImportRoute } from '../../../routes/workspaces/$workspaceId/contacts/imports/new.tsx'
import { Route as newContactRoute } from '../../../routes/workspaces/$workspaceId/contacts/new.tsx'
import { Route as contactsEditRoute } from '../../../routes/workspaces/$workspaceId/contacts_/$contactId/edit.tsx'
import { Route as contactsDetailRoute } from '../../../routes/workspaces/$workspaceId/contacts_/$contactId/index.tsx'
import { contactFullName, contactIdentifier } from '../../../utils/contactName.ts'
import { contactProfile } from '../../../utils/contactProfile.ts'
import { serverPage } from '../../../utils/serverPage.ts'
import { channelOf, CHANNELS, stateOf, STATES } from './data.ts'
import type { ChannelFilterValue, ProtoContact } from './data.ts'

const PAGE_SIZE = 10

const optionsOf = (items: string[]) =>
  uniq(items)
    .toSorted()
    .map((value) => ({ value, label: value }))

// A chip that picks any of several values.
export function CheckChip<T extends string>({
  label,
  options,
  value,
  onChange,
}: {
  label: string
  options: { value: T; label: string }[]
  value: T[]
  onChange: (value: T[]) => void
}) {
  const names = options.filter((item) => value.includes(item.value)).map((item) => item.label)
  return (
    <DataGrid.FilterChip
      label={label}
      value={names.length > 0 ? names.join(', ') : undefined}
      onClear={() => onChange([])}
    >
      <Checkbox.Group value={value} onChange={onChange}>
        <ScrollArea.Autosize mah={280} miw={180}>
          <Stack gap="xs">
            {options.map((item) => (
              <Checkbox key={item.value} value={item.value} label={item.label} />
            ))}
          </Stack>
        </ScrollArea.Autosize>
      </Checkbox.Group>
    </DataGrid.FilterChip>
  )
}

// The one filter in place of a chip per Channel: a Channel (or any), then its states.
export function ChannelChip({
  value,
  onChange,
}: {
  value: ChannelFilterValue | null
  onChange: (value: ChannelFilterValue | null) => void
}) {
  const channel = value?.channel ?? 'any'
  const states = value?.states ?? []
  const text = states.map((state) => stateOf(state).label).join(', ')
  const name = channel === 'any' ? 'Any channel' : channelOf(channel).label
  return (
    <DataGrid.FilterChip
      label="Channel"
      value={states.length > 0 ? `${name}: ${text}` : undefined}
      onClear={() => onChange(null)}
    >
      <Stack gap="sm" miw={220}>
        <Select
          label="Channel"
          allowDeselect={false}
          comboboxProps={{ withinPortal: false }}
          data={[
            { value: 'any', label: 'Any channel' },
            ...CHANNELS.map((item) => ({ value: item.id, label: item.label })),
          ]}
          value={channel}
          onChange={(next) => onChange({ channel: next ?? 'any', states })}
        />
        <Checkbox.Group
          label="State"
          value={states}
          onChange={(next) => onChange({ channel, states: next })}
        >
          <Stack gap="xs" mt="xs">
            {STATES.map((state) => (
              <Checkbox key={state.id} value={state.id} label={state.label} />
            ))}
          </Stack>
        </Checkbox.Group>
      </Stack>
    </DataGrid.FilterChip>
  )
}

// Every action is a stub: it says what it would do and changes nothing.
export function BulkActions({
  picked,
  clear,
  size = 'grid-toolbar',
}: {
  picked: ProtoContact[]
  clear: () => void
  size?: string
}) {
  const notify = useNotify()
  const confirm = useConfirmation()
  const count = picked.length
  const people = count === 1 ? '1 contact' : `${count} contacts`
  const tags = uniq(picked.flatMap((contact) => contact.tags)).toSorted()
  const stub = (what: string) => {
    notify({ outcome: 'info', message: `Prototype: ${what}. Nothing was changed.` })
    clear()
  }
  return (
    <>
      <Menu>
        <Menu.Target>
          <Button variant="default" size={size} leftSection={<Icon icon={IconTag} />}>
            {'Add tag'}
          </Button>
        </Menu.Target>
        <Menu.Dropdown>
          {['vip', 'webinar', 'win-back'].map((tag) => (
            <Menu.Item key={tag} onClick={() => stub(`"${tag}" added to ${people}`)}>
              {tag}
            </Menu.Item>
          ))}
        </Menu.Dropdown>
      </Menu>
      <Menu>
        <Menu.Target>
          <Button
            variant="default"
            size={size}
            leftSection={<Icon icon={IconTagOff} />}
            disabled={tags.length === 0}
          >
            {'Remove tag'}
          </Button>
        </Menu.Target>
        <Menu.Dropdown>
          {tags.map((tag) => {
            const having = picked.filter((contact) => contact.tags.includes(tag)).length
            return (
              <Menu.Item
                key={tag}
                rightSection={
                  <Text size="xs" c="dimmed">
                    {`${having} of ${count}`}
                  </Text>
                }
                onClick={() => stub(`"${tag}" removed from ${having} of ${count}`)}
              >
                {tag}
              </Menu.Item>
            )
          })}
        </Menu.Dropdown>
      </Menu>
      <Button
        variant="default"
        size={size}
        leftSection={<Icon icon={IconDownload} />}
        onClick={() => stub(`${people} exported to CSV`)}
      >
        {'Export CSV'}
      </Button>
      <Button
        variant="default"
        size={size}
        leftSection={<Icon icon={IconTrash} />}
        onClick={() =>
          confirm({
            title: `Erase ${people}`,
            description:
              'Their profile, history and consent records are erased. This cannot be undone.',
            typedName: String(count),
            confirmLabel: 'Erase',
            onConfirm: () => stub(`${people} erased`),
          })
        }
      >
        {'Erase'}
      </Button>
    </>
  )
}

// The page and its table. A variant gives its Channel columns, its filters, what stands between
// the header and the table, and its selection bar (none: the list has no selection).
export function ProtoPage({
  contacts,
  channelColumns,
  filters,
  above,
  selectionBar,
  exportInBar = false,
  onReset,
}: {
  contacts: ProtoContact[]
  channelColumns: DataGridColumnDef<ProtoContact>[]
  filters: ReactNode
  above?: ReactNode
  // The export is only in the action bar, so the toolbar has none.
  exportInBar?: boolean
  selectionBar?: (selection: {
    picked: ProtoContact[]
    matching: ProtoContact[]
    pageCount: number
    pickAll: () => void
    clear: () => void
  }) => ReactNode
  onReset?: string
}) {
  const { workspaceId } = contactsRoute.useParams()
  const notify = useNotify()
  const [text, setText] = useState('')
  const [tags, setTags] = useState<string[]>([])
  const [countries, setCountries] = useState<string[]>([])
  const [selection, setSelection] = useState<RowSelectionState>({})
  // A change of a filter starts from page one and clears the selection (docs/standards/ui.md).
  const filterKey = JSON.stringify([text, tags, countries, onReset])
  const [paged, setPaged] = useState({ key: filterKey, page: 1 })
  if (paged.key !== filterKey) {
    setPaged({ key: filterKey, page: 1 })
    setSelection({})
  }
  const matching = contacts.filter(
    (contact) =>
      `${contactFullName(contact)} ${contact.email}`.toLowerCase().includes(text.toLowerCase()) &&
      (tags.length === 0 || contact.tags.some((tag) => tags.includes(tag))) &&
      (countries.length === 0 || countries.includes(contact.country ?? '')),
  )
  const rows = matching.slice((paged.page - 1) * PAGE_SIZE, paged.page * PAGE_SIZE)
  const picked = matching.filter((contact) => selection[contact.id])
  const clear = () => setSelection({})

  return (
    <Stack flex={1} pb={80}>
      <PageHeader title="Contacts" order={1} description="contacts">
        <AddSplitButton
          label="Add contact"
          to={newContactRoute.to}
          params={{ workspaceId }}
          search
          moreLabel="More ways to add"
        >
          <MenuItemLink
            leftSection={<Icon icon={IconUpload} />}
            to={newImportRoute.to}
            params={{ workspaceId }}
            search
          >
            {'Import CSV'}
          </MenuItemLink>
        </AddSplitButton>
      </PageHeader>
      {above}
      <DataTable<ProtoContact>
        attributes={{ table: { 'aria-label': 'Contacts' } }}
        data={rows}
        getRowId={(contact) => contact.id}
        rowClick={{ link: (contact) => contactProfile(workspaceId, contact.id) }}
        noMatch={{
          active: true,
          onClear: () => {
            setText('')
            setTags([])
            setCountries([])
          },
        }}
        options={{
          ...serverPage(
            { page: paged.page, pageSize: PAGE_SIZE, totalItems: matching.length },
            (page) => {
              setPaged({ key: filterKey, page })
              clear()
            },
          ),
          manualFiltering: true,
          globalFilter: text,
          onGlobalFilterChange: (update) => setText(functionalUpdate(update, text) ?? ''),
          ...(selectionBar && {
            withRowSelection: true,
            rowSelection: selection,
            onRowSelectionChange: setSelection,
          }),
        }}
        toolbarFilter={
          <>
            <DataGrid.GlobalFilter flex="1 1 12rem" placeholder="Search name or email" />
            <CheckChip
              label="Tags"
              options={optionsOf(contacts.flatMap((contact) => contact.tags))}
              value={tags}
              onChange={setTags}
            />
            <CheckChip
              label="Country"
              options={optionsOf(contacts.flatMap((contact) => contact.country ?? []))}
              value={countries}
              onChange={setCountries}
            />
            {filters}
            <DataGrid.FilterChip label="Left topic" />
          </>
        }
        {...(!exportInBar && {
          tableActions: (
            <TableToolbarAction
              label="Export CSV"
              onClick={() => {
                notify({ outcome: 'info', message: 'Prototype: not exported.' })
              }}
            />
          ),
        })}
        columns={[
          {
            accessorKey: 'email',
            header: 'Contact',
            cell: ({ row }) => <ContactCell workspaceId={workspaceId} contact={row.original} />,
          },
          {
            accessorKey: 'country',
            header: 'Country',
            size: 100,
            cell: ({ row }) =>
              row.original.country ? <CountryFlag code={row.original.country} /> : '-',
          },
          ...channelColumns,
          {
            accessorKey: 'createdAt',
            header: 'Added',
            cell: ({ row }) => <RelativeTime value={row.original.createdAt} />,
          },
          {
            id: 'actions',
            header: 'Actions',
            meta: { type: 'actions' },
            cell: ({ row }) => (
              <RowActionsMenu>
                <MenuItemLink
                  leftSection={<Icon icon={IconEye} />}
                  to={contactsDetailRoute.to}
                  params={{ workspaceId, contactId: row.original.id }}
                >
                  {'View'}
                </MenuItemLink>
                <MenuItemLink
                  leftSection={<Icon icon={IconPencil} />}
                  to={contactsEditRoute.to}
                  params={{ workspaceId, contactId: row.original.id }}
                >
                  {'Edit'}
                </MenuItemLink>
                <Menu.Divider />
                <Menu.Item
                  leftSection={<Icon icon={IconTrash} />}
                  onClick={() => {
                    notify({
                      outcome: 'info',
                      message: `Prototype: ${contactIdentifier(row.original) ?? 'the contact'} was not erased.`,
                    })
                  }}
                >
                  {'Erase'}
                </Menu.Item>
              </RowActionsMenu>
            ),
          },
        ]}
      >
        {selectionBar?.({
          picked,
          matching,
          pageCount: rows.length,
          pickAll: () =>
            setSelection(Object.fromEntries(matching.map((contact) => [contact.id, true]))),
          clear,
        })}
        <DataGrid.Footer withPageSize={false} />
      </DataTable>
      <Outlet />
    </Stack>
  )
}

export function PrototypeSwitcher<K extends string>({
  variants,
  current,
  onChange,
}: {
  variants: { key: K; name: string }[]
  current: K
  onChange: (key: K) => void
}) {
  const index = variants.findIndex((variant) => variant.key === current)
  const step = (by: number) => {
    const next = variants[(index + by + variants.length) % variants.length]
    if (next) {
      onChange(next.key)
    }
  }
  // useHotkeys ignores the keys typed into a field.
  useHotkeys([
    ['ArrowLeft', () => step(-1)],
    ['ArrowRight', () => step(1)],
  ])
  if (!import.meta.env.DEV) {
    return null
  }
  return (
    <Affix position={{ top: 6, left: 0, right: 0 }} w="fit-content" mx="auto">
      <Paper bg="dark.8" c="white" radius="xl" shadow="lg" px="sm" py={6}>
        <Group gap="sm" wrap="nowrap">
          <ActionIcon variant="white" radius="xl" aria-label="Previous" onClick={() => step(-1)}>
            <Icon icon={IconArrowLeft} />
          </ActionIcon>
          <Text size="sm" miw={300} ta="center">
            {`${current.toUpperCase()} (${variants[index]?.name})`}
          </Text>
          <ActionIcon variant="white" radius="xl" aria-label="Next" onClick={() => step(1)}>
            <Icon icon={IconArrowRight} />
          </ActionIcon>
        </Group>
      </Paper>
    </Affix>
  )
}
