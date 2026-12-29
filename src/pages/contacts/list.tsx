import {
  Checkbox,
  Group,
  Pill,
  Select,
  Stack,
  ThemeIcon,
  Tooltip,
  VisuallyHidden,
} from '@mantine/core'
import { DataGrid, selectFilterFn, useDataGridContext } from '@mantine/data-grid'
import { useDisclosure } from '@mantine/hooks'
import { IconEye, IconPencil, IconUpload } from '@tabler/icons-react'
import { useQueries, useQuery } from '@tanstack/react-query'
import { Outlet } from '@tanstack/react-router'
import { union } from 'es-toolkit'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'

import { ContactCell } from '../../components/ContactCell.tsx'
import { CountryFlag } from '../../components/CountryFlag.tsx'
import { GridSinceFilter } from '../../components/DateFilters.tsx'
import { Icon } from '../../components/Icon.tsx'
import { PagedTable } from '../../components/PagedTable.tsx'
import { AddSplitButton, EmptyAddLink } from '../../components/PageHeader.tsx'
import { RelativeTime } from '../../components/RelativeTime.tsx'
import { MenuItemLink } from '../../components/RouterLink.tsx'
import { RowActionsMenu } from '../../components/RowActionsMenu.tsx'
import { TopicSelect } from '../../components/TopicSelect.tsx'
import {
  ChannelState as zChannelState,
  ChannelStateChannel as zChannelStateChannel,
} from '../../generated/site-orval/forms.ts'
import { SiteContactsSort } from '../../generated/site-orval/models.ts'
import type {
  ChannelState,
  ChannelStateChannel,
  SiteContactListItem,
  SortDirection,
} from '../../generated/site-orval/models.ts'
import { getSiteContactsListQueryOptions } from '../../generated/site-orval/site-contacts/site-contacts.ts'
import { getSiteTagsListQueryOptions } from '../../generated/site-orval/site-tags/site-tags.ts'
import { getSiteTopicsGetQueryOptions } from '../../generated/site-orval/site-topics/site-topics.ts'
import { Route as contactsRoute } from '../../routes/workspaces/$workspaceId/contacts.tsx'
import { Route as newImportRoute } from '../../routes/workspaces/$workspaceId/contacts/imports/new.tsx'
import { Route as newContactRoute } from '../../routes/workspaces/$workspaceId/contacts/new.tsx'
import { Route as contactsEditRoute } from '../../routes/workspaces/$workspaceId/contacts_/$contactId/edit.tsx'
import { Route as contactsDetailRoute } from '../../routes/workspaces/$workspaceId/contacts_/$contactId/index.tsx'
import { withPage } from '../../searchSchemas.ts'
import { channelIcons } from '../../utils/channelIcons.ts'
import { columnFilters } from '../../utils/columnFilters.ts'
import { contactIdentifier } from '../../utils/contactName.ts'
import { contactProfile } from '../../utils/contactProfile.ts'
import { countryOptions } from '../../utils/countries.ts'
import { formatList } from '../../utils/list.ts'
import {
  contactsFilterQuery,
  tagSuggestionsParams,
  contactsListParams,
} from '../../utils/listParams.ts'
import { can } from '../../utils/permissions.ts'
import { workspaceOptions } from '../../utils/workspace.ts'
import { channelStateColors } from './channelConsent.ts'
import { ContactActionItems } from './ContactActionItems.tsx'
import { ContactErasures } from './ContactErasures.tsx'
import { ContactSelectionBar } from './ContactSelectionBar.tsx'
import { useContactActions } from './useContactActions.ts'

// The filter of the Tags column: the Workspace's Tags (the first hundred), fetched once the chip
// first opens, and the Tags of the URL, so a link to a Tag the first page misses still shows it.
function TagsFilter({ workspaceId, picked }: { workspaceId: string; picked: string[] }) {
  const [opened, { open }] = useDisclosure(false)
  const tags = useQuery({
    ...getSiteTagsListQueryOptions(workspaceId, tagSuggestionsParams()),
    enabled: opened,
  })
  const names = (tags.data?.items ?? []).map((item) => item.name)
  return (
    <DataGrid.SelectFilter
      column="tags"
      searchable
      data={union(picked, names)}
      popoverProps={{
        onChange: (next) => {
          if (next) {
            open()
          }
        },
      }}
    />
  )
}

// The one filter of the Channels column (ADR 0213): a Channel, or any, and the states on it, so the
// toolbar does not grow with the Channels. A Channel alone narrows nothing: until a state is picked
// it is the chip's own and the route does not hold it.
function ChannelFilter({
  channel: filtered,
  states,
}: {
  channel: ChannelStateChannel | undefined
  states: ChannelState[]
}) {
  const { t } = useTranslation()
  const { table } = useDataGridContext()
  const [chosen, setChosen] = useState(filtered)
  const channel = states.length > 0 ? filtered : chosen
  // Both params change in one navigation, which ends once the new list is in: until then the chip
  // keeps the Channel itself, so a second state picked meanwhile is asked on it too.
  const filterBy = (next: ChannelStateChannel | undefined, nextStates: ChannelState[]) => {
    setChosen(next)
    table.setColumnFilters((filters) => [
      ...filters.filter(({ id }) => id !== 'channel' && id !== 'channelState'),
      ...(nextStates.length > 0 ? columnFilters({ channel: next, channelState: nextStates }) : []),
    ])
  }
  const anyChannel = t(($) => $.contacts.channelFilter.any)
  const label = t(($) => $.contacts.channelFilter.channel)
  return (
    <DataGrid.FilterChip
      label={label}
      value={
        states.length > 0
          ? t(($) => $.contacts.channelFilter.value, {
              channel: channel ? t(($) => $.broadcasts.channels[channel]) : anyChannel,
              states: states.map((state) => t(($) => $.channelStates[state])).join(', '),
            })
          : undefined
      }
      onClear={() => filterBy(undefined, [])}
    >
      <Stack gap="sm" miw={220}>
        <Select
          label={label}
          allowDeselect={false}
          // Inside the chip's popover, which a click outside it closes.
          comboboxProps={{ withinPortal: false }}
          data={[
            { value: 'any', label: anyChannel },
            ...zChannelStateChannel.options.map((value) => ({
              value,
              label: t(($) => $.broadcasts.channels[value]),
            })),
          ]}
          value={channel ?? 'any'}
          onChange={(value) => {
            const next = zChannelStateChannel.options.find((option) => option === value)
            if (states.length > 0) {
              filterBy(next, states)
            } else {
              setChosen(next)
            }
          }}
        />
        <Checkbox.Group
          label={t(($) => $.contacts.channelFilter.state)}
          withBlockChildren
          value={states}
          onChange={(next) => filterBy(channel, next)}
        >
          <Stack gap="xs">
            {zChannelState.options.map((state) => (
              <Checkbox key={state} value={state} label={t(($) => $.channelStates[state])} />
            ))}
          </Stack>
        </Checkbox.Group>
      </Stack>
    </DataGrid.FilterChip>
  )
}

// The selected filter values come from the URL and resolve independently of the picker search.
function LeftTopicFilter({ workspaceId, picked }: { workspaceId: string; picked: string[] }) {
  const { t } = useTranslation()
  const { table } = useDataGridContext()
  const column = table.getColumn('leftTopic')
  const selected = useQueries({
    queries: picked.map((id) => getSiteTopicsGetQueryOptions(workspaceId, id)),
  })
  const labels = selected.map(({ data }) => {
    if (!data) {
      return t(($) => $.topics.choices.unavailableFilter)
    }
    return data.archived ? t(($) => $.conditions.archivedSender, { name: data.name }) : data.name
  })
  const label = t(($) => $.contacts.leftTopicFilter)
  return (
    <DataGrid.FilterChip
      label={label}
      value={labels.length > 0 ? formatList(labels) : undefined}
      onClear={() => column?.setFilterValue(undefined)}
    >
      <Stack gap="xs" miw={220}>
        <Group gap="xs">
          {picked.map((id, index) => (
            <Pill
              key={id}
              withRemoveButton
              removeButtonProps={{
                'aria-label': t(($) => $.topics.choices.removeFilter, {
                  name: labels[index] ?? label,
                }),
              }}
              onRemove={() => column?.setFilterValue(picked.filter((value) => value !== id))}
            >
              {labels[index]}
            </Pill>
          ))}
        </Group>
        <TopicSelect
          workspaceId={workspaceId}
          includeArchived
          excludedIds={picked}
          value={null}
          aria-label={label}
          onChange={(topic) => {
            if (topic) {
              column?.setFilterValue([...picked, topic.id])
            }
          }}
        />
      </Stack>
    </DataGrid.FilterChip>
  )
}

// ChannelStates is a Contact's state on each Channel it has a Destination on as a row of the
// Channels' icons, each in its state's color, so a row does not grow with the Channels of the app.
// The Channel and the state name the icon, in its tooltip and, hidden, in the text: a color alone
// says no state.
function ChannelStates({ record }: { record: SiteContactListItem }) {
  const { t } = useTranslation()
  const channels = zChannelStateChannel.options.filter(
    (channel) => record[`${channel}State`] !== 'none',
  )
  if (channels.length === 0) {
    return '-'
  }
  return (
    <Group gap={4} wrap="nowrap">
      {channels.map((channel) => {
        const state = record[`${channel}State`]
        const Glyph = channelIcons[channel]
        const name = `${t(($) => $.broadcasts.channels[channel])}: ${t(($) => $.channelStates[state])}`
        return (
          <Tooltip key={channel} label={name}>
            <ThemeIcon variant="transparent" size="sm" color={channelStateColors[state]}>
              <Icon icon={Glyph} />
              <VisuallyHidden>{name}</VisuallyHidden>
            </ThemeIcon>
          </Tooltip>
        )
      })}
    </Group>
  )
}

// The direction a column sorts in until the person turns it: by email A to Z, by when the Contact
// was added the newest first.
const defaultDirection = (column: SiteContactsSort) =>
  column === SiteContactsSort.email ? 'asc' : 'desc'

export function ContactsListPage() {
  const navigate = contactsRoute.useNavigate()
  const { t } = useTranslation()
  const { workspaceId } = contactsRoute.useParams()
  const search = contactsRoute.useSearch()
  // Importing a file is offered only with contacts:import (the API refuses everyone else).
  const { data: workspace } = useQuery(workspaceOptions(workspaceId))
  const contactActions = useContactActions(workspaceId)
  const [watchedErasureId, setWatchedErasureId] = useState<string>()
  const { sort, direction } = search

  // A column picked anew starts in its own direction; the column already sorted by turns round. The
  // default order is the absent params, so the plain URL is the list, and a new order starts again
  // from the first page.
  const changeSort = (nextColumn: string, nextDirection: SortDirection) => {
    const nextSort =
      nextColumn === SiteContactsSort.email ? SiteContactsSort.email : SiteContactsSort.createdAt
    const turned = nextSort === sort ? nextDirection : defaultDirection(nextSort)
    void navigate({
      search: (prev) => ({
        ...prev,
        sort: nextSort === SiteContactsSort.createdAt ? undefined : nextSort,
        direction: turned === defaultDirection(nextSort) ? undefined : turned,
        page: 1,
      }),
      replace: true,
    })
  }

  return (
    // The space under the table keeps its last row and the pages clear of the bar of the selection.
    <Stack flex={1} pb={80}>
      <PagedTable
        onPageChange={(next) => void navigate({ search: withPage(next) })}
        options={getSiteContactsListQueryOptions(workspaceId, contactsListParams(search))}
        search={search}
        loadErrorTitle={t(($) => $.alerts.loadErrorTitle)}
        collection={t(($) => $.nav.contacts)}
        pageHeader={{
          description: 'contacts',
          add: (
            <AddSplitButton
              label={t(($) => $.contacts.addContact)}
              to={newContactRoute.to}
              params={{ workspaceId }}
              search
              moreLabel={t(($) => $.contacts.moreWaysToAdd)}
            >
              {can(workspace, 'contacts:import') && (
                <MenuItemLink
                  leftSection={<Icon icon={IconUpload} />}
                  to={newImportRoute.to}
                  params={{ workspaceId }}
                  search
                  resetScroll={false}
                >
                  {t(($) => $.contacts.importCsv)}
                </MenuItemLink>
              )}
            </AddSplitButton>
          ),
          search: <DataGrid.GlobalFilter placeholder={t(($) => $.contacts.searchNameOrEmail)} />,
          toolbar: (
            <>
              <TagsFilter workspaceId={workspaceId} picked={search.tags ?? []} />
              <DataGrid.SelectFilter column="country" searchable data={countryOptions} />
              <ChannelFilter channel={search.channel} states={search.channelState ?? []} />
              <LeftTopicFilter workspaceId={workspaceId} picked={search.leftTopic ?? []} />
              <GridSinceFilter column="createdAfter" />
              <GridSinceFilter column="updatedAfter" />
            </>
          ),
        }}
        notice={
          can(workspace, 'contacts:erase') ? (
            <ContactErasures
              workspaceId={workspaceId}
              watchedId={watchedErasureId}
              onWatch={setWatchedErasureId}
            />
          ) : null
        }
        empty={{
          title: t(($) => $.contacts.noRecords),
          action: (
            <EmptyAddLink
              label={t(($) => $.contacts.addContact)}
              to={newContactRoute.to}
              params={{ workspaceId }}
              search
            />
          ),
        }}
        // The Tags, the Channel and the state are filtered by, not shown as columns: a row stays one
        // line, and the Channels column shows the states.
        columnVisibility={{
          tags: false,
          channel: false,
          channelState: false,
          leftTopic: false,
          createdAfter: false,
          updatedAfter: false,
        }}
        sort={{
          column: sort,
          direction: direction ?? defaultDirection(sort),
          onChange: changeSort,
        }}
        rowClick={{ link: (record) => contactProfile(workspaceId, record.id) }}
        selection={{
          rowId: (record) => record.id,
          bar: (selected) => (
            <ContactSelectionBar
              workspaceId={workspaceId}
              selected={selected}
              filter={contactsFilterQuery(search)}
              onErasureStarted={setWatchedErasureId}
            />
          ),
        }}
        columns={[
          {
            accessorKey: SiteContactsSort.email,
            header: t(($) => $.table.contact),
            enableSorting: true,
            cell: ({ row: { original: record } }) => (
              <ContactCell workspaceId={workspaceId} contact={record} />
            ),
          },
          {
            accessorKey: 'tags',
            header: t(($) => $.table.tags),
            filterFn: selectFilterFn,
          },
          {
            id: 'leftTopic',
            accessorFn: () => undefined,
            header: t(($) => $.contacts.leftTopicFilter),
            filterFn: selectFilterFn,
          },
          {
            accessorKey: 'country',
            header: t(($) => $.table.country),
            // A flag: the header's width, not the grid's default.
            size: 100,
            filterFn: selectFilterFn,
            cell: ({ row: { original: record } }) =>
              record.country ? <CountryFlag code={record.country} /> : '-',
          },
          {
            id: 'channel',
            accessorFn: () => undefined,
            header: t(($) => $.contacts.channelFilter.channel),
            filterFn: selectFilterFn,
          },
          {
            id: 'channelState',
            accessorFn: () => undefined,
            header: t(($) => $.contacts.channelFilter.state),
            filterFn: selectFilterFn,
          },
          {
            id: 'createdAfter',
            accessorFn: () => undefined,
            header: t(($) => $.contacts.createdSinceFilter),
            filterFn: selectFilterFn,
          },
          {
            id: 'updatedAfter',
            accessorFn: () => undefined,
            header: t(($) => $.contacts.updatedSinceFilter),
            filterFn: selectFilterFn,
          },
          {
            id: 'channels',
            header: t(($) => $.contacts.channelsTitle),
            cell: ({ row: { original: record } }) => <ChannelStates record={record} />,
          },
          {
            accessorKey: SiteContactsSort.createdAt,
            header: t(($) => $.table.added),
            enableSorting: true,
            cell: ({ row: { original: record } }) => <RelativeTime value={record.createdAt} />,
          },
          {
            id: 'actions',
            header: t(($) => $.table.actions),
            meta: { type: 'actions' },
            cell: ({ row: { original: record } }) => (
              <RowActionsMenu>
                <MenuItemLink
                  leftSection={<Icon icon={IconEye} />}
                  to={contactsDetailRoute.to}
                  params={{ workspaceId, contactId: record.id }}
                >
                  {t(($) => $.actions.view)}
                </MenuItemLink>
                <MenuItemLink
                  leftSection={<Icon icon={IconPencil} />}
                  to={contactsEditRoute.to}
                  params={{ workspaceId, contactId: record.id }}
                >
                  {t(($) => $.actions.edit)}
                </MenuItemLink>
                <ContactActionItems
                  actions={contactActions}
                  contactId={record.id}
                  name={contactIdentifier(record) ?? record.id}
                  afterOthers
                />
              </RowActionsMenu>
            ),
          },
        ]}
      />
      <Outlet />
    </Stack>
  )
}
