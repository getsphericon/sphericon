import {
  Button,
  Group,
  Menu,
  Modal,
  Pill,
  Stack,
  ThemeIcon,
  Tooltip,
  VisuallyHidden,
} from '@mantine/core'
import { DataGrid, selectFilterFn, useDataGridContext } from '@mantine/data-grid'
import type { DataGridColumnDef } from '@mantine/data-grid'
import { useDisclosure } from '@mantine/hooks'
import { IconEye, IconPencil, IconUpload } from '@tabler/icons-react'
import { useQueries, useQuery, useQueryClient } from '@tanstack/react-query'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'

import { ContactCell } from '../../components/ContactCell.tsx'
import { ContactCsvExportModal } from '../../components/ContactCsvExportModal.tsx'
import { CountryFlag } from '../../components/CountryFlag.tsx'
import { PagedTable } from '../../components/PagedTable.tsx'
import { AddSplitButton } from '../../components/PageHeader.tsx'
import { RelativeTime } from '../../components/RelativeTime.tsx'
import { MenuItemLink } from '../../components/RouterLink.tsx'
import { RowActionsMenu } from '../../components/RowActionsMenu.tsx'
import { TableToolbarAction } from '../../components/TableRefresh.tsx'
import { TopicSelect } from '../../components/TopicSelect.tsx'
import {
  ChannelState as zChannelState,
  ChannelStateChannel as zChannelStateChannel,
} from '../../generated/site-orval/forms.ts'
import type {
  ChannelState,
  ChannelStateChannel,
  SiteContactListItem,
} from '../../generated/site-orval/models.ts'
import {
  getSiteContactsListQueryKey,
  getSiteContactsListQueryOptions,
} from '../../generated/site-orval/site-contacts/site-contacts.ts'
import { getSiteTagsListQueryOptions } from '../../generated/site-orval/site-tags/site-tags.ts'
import { getSiteTopicsGetQueryOptions } from '../../generated/site-orval/site-topics/site-topics.ts'
import { Route as contactsEditRoute } from '../../routes/workspaces/$workspaceId/contacts/$contactId/edit.tsx'
import { Route as contactsDetailRoute } from '../../routes/workspaces/$workspaceId/contacts/$contactId/index.tsx'
import { Route as contactsRoute } from '../../routes/workspaces/$workspaceId/contacts/index.tsx'
import { withPage } from '../../searchSchemas.ts'
import { channelIcons } from '../../utils/channelIcons.ts'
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
import { ContactImportDetails } from './importPage.tsx'
import { ContactImportUpload } from './importUpload.tsx'
import { ContactCreateModal } from './resource.tsx'
import { useContactActions } from './useContactActions.ts'

// The filter of the Tags column: the Workspace's Tags (the first hundred), fetched once the chip
// first opens, and the Tags of the URL, so a link to a Tag the first page misses still shows it.
function TagsFilter({ workspaceId, picked }: { workspaceId: string; picked: string[] }) {
  const [opened, setOpened] = useState(false)
  const tags = useQuery({
    ...getSiteTagsListQueryOptions(workspaceId, tagSuggestionsParams()),
    enabled: opened,
  })
  const names = (tags.data?.items ?? []).map((item) => item.name)
  return (
    <DataGrid.SelectFilter
      column="tags"
      searchable
      data={[...new Set([...picked, ...names])]}
      popoverProps={{
        onChange: (next) => {
          if (next) {
            setOpened(true)
          }
        },
      }}
    />
  )
}

// The column of a Contact's Channel state on one Channel (ADR 0213): hidden, it holds the filter
// of the state's chip, named by its header, by any of the states picked.
function channelStateColumn(
  channel: ChannelStateChannel,
  header: string,
): DataGridColumnDef<SiteContactListItem> {
  return { accessorKey: `${channel}State`, header, filterFn: selectFilterFn }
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

// ChannelStates is a Contact's state on every Channel as a row of the Channels' icons, each in its
// place and in its state's color, a Channel without a destination dimmed. The Channel and the state
// name the icon, in its tooltip and, hidden, in the text: a color alone says no state.
function ChannelStates({
  record,
  label,
}: {
  record: SiteContactListItem
  label: (channel: ChannelStateChannel, state: ChannelState) => string
}) {
  return (
    <Group gap={4} wrap="nowrap">
      {zChannelStateChannel.options.map((channel) => {
        const state = record[`${channel}State`]
        const Icon = channelIcons[channel]
        const name = label(channel, state)
        return (
          <Tooltip key={channel} label={name}>
            <ThemeIcon
              variant="transparent"
              size="sm"
              {...(state === 'none'
                ? { c: 'dimmed', opacity: 0.4 }
                : { color: channelStateColors[state] })}
            >
              <Icon size={16} stroke={1.5} aria-hidden />
              <VisuallyHidden>{name}</VisuallyHidden>
            </ThemeIcon>
          </Tooltip>
        )
      })}
    </Group>
  )
}

// The `importId` search param is the id of an import, or NEW_IMPORT while a file is being chosen
// for a new one. The page reads it once as an ImportView, so no branch compares the string.
const NEW_IMPORT = 'new'

type ImportView = { kind: 'upload' } | { kind: 'details'; importId: string }

function importViewOf(importId: string | undefined): ImportView | undefined {
  if (!importId) {
    return undefined
  }
  return importId === NEW_IMPORT ? { kind: 'upload' } : { kind: 'details', importId }
}

function importIdOf(view: ImportView | undefined): string | undefined {
  if (!view) {
    return undefined
  }
  return view.kind === 'upload' ? NEW_IMPORT : view.importId
}

export function ContactsListPage() {
  const queryClient = useQueryClient()
  const navigate = contactsRoute.useNavigate()
  const { t } = useTranslation()
  const { workspaceId } = contactsRoute.useParams()
  const search = contactsRoute.useSearch()
  const importView = importViewOf(search.importId)
  const [createOpened, { open: openCreate, close: closeCreate }] = useDisclosure(false)
  const [exportOpened, { open: openExport, close: closeExport }] = useDisclosure(false)
  // Importing a file is offered only with contacts:import (the API refuses everyone else).
  const { data: workspace } = useQuery(workspaceOptions(workspaceId))
  const contactActions = useContactActions(workspaceId)
  const showImport = (next: ImportView | undefined) =>
    void navigate({
      search: (prev) => ({
        ...prev,
        importId: importIdOf(next),
      }),
      replace: true,
    })
  const stateLabel = (state: ChannelState) => t(($) => $.channelStates[state])
  const stateOptions = zChannelState.options.map((state) => ({
    value: state,
    label: stateLabel(state),
  }))

  return (
    <Stack flex={1}>
      <Modal
        opened={importView !== undefined}
        onClose={() => {
          showImport(undefined)
          if (importView?.kind === 'details') {
            void queryClient.invalidateQueries({
              queryKey: getSiteContactsListQueryKey(workspaceId),
            })
          }
        }}
        size={importView?.kind === 'upload' ? 'md' : 'xl'}
        title={t(($) => $.contactImports.uploadTitle)}
      >
        {importView?.kind === 'upload' && (
          <ContactImportUpload
            workspaceId={workspaceId}
            onUploaded={(importId) => showImport({ kind: 'details', importId })}
          />
        )}
        {importView?.kind === 'details' && (
          <ContactImportDetails workspaceId={workspaceId} importId={importView.importId} />
        )}
      </Modal>
      <ContactCreateModal opened={createOpened} onClose={closeCreate} />
      <ContactCsvExportModal
        workspaceId={workspaceId}
        filter={contactsFilterQuery(search)}
        opened={exportOpened}
        onClose={closeExport}
      />
      <PagedTable
        onPageChange={(next) => void navigate({ search: withPage(next) })}
        options={getSiteContactsListQueryOptions(workspaceId, contactsListParams(search))}
        search={search}
        loadErrorTitle={t(($) => $.alerts.loadErrorTitle)}
        collection={t(($) => $.nav.contacts)}
        pageHeader={{
          add: (
            <AddSplitButton
              label={t(($) => $.contacts.addContact)}
              onClick={openCreate}
              moreLabel={t(($) => $.contacts.moreWaysToAdd)}
            >
              {can(workspace, 'contacts:import') && (
                <Menu.Item
                  leftSection={<IconUpload size={16} />}
                  onClick={() => showImport({ kind: 'upload' })}
                >
                  {t(($) => $.contacts.importCsv)}
                </Menu.Item>
              )}
            </AddSplitButton>
          ),
          tableActions: can(workspace, 'contacts:export') && (
            <TableToolbarAction label={t(($) => $.contactCsvExport.action)} onClick={openExport} />
          ),
          search: <DataGrid.GlobalFilter placeholder={t(($) => $.contacts.searchNameOrEmail)} />,
          toolbar: (
            <>
              <TagsFilter workspaceId={workspaceId} picked={search.tags ?? []} />
              <DataGrid.SelectFilter column="country" searchable data={countryOptions} />
              {zChannelStateChannel.options.map((channel) => (
                <DataGrid.SelectFilter
                  key={channel}
                  column={`${channel}State`}
                  data={stateOptions}
                />
              ))}
              <LeftTopicFilter workspaceId={workspaceId} picked={search.leftTopic ?? []} />
            </>
          ),
        }}
        empty={{
          title: t(($) => $.contacts.noRecords),
          action: (
            <Button variant="default" onClick={openCreate}>
              {t(($) => $.contacts.addContact)}
            </Button>
          ),
        }}
        // The Tags and each Channel's state are filtered by, not shown as columns: a row stays one
        // line, and the Channels column shows every state.
        columnVisibility={{
          tags: false,
          emailState: false,
          smsState: false,
          telegramState: false,
          leftTopic: false,
        }}
        rowClick={{ link: (record) => contactProfile(workspaceId, record.id) }}
        columns={[
          {
            accessorKey: 'email',
            header: t(($) => $.table.contact),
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
          ...zChannelStateChannel.options.map((channel) =>
            channelStateColumn(
              channel,
              t(($) => $.contacts.channelStateFilters[channel]),
            ),
          ),
          {
            id: 'channels',
            header: t(($) => $.contacts.channelsTitle),
            cell: ({ row: { original: record } }) => (
              <ChannelStates
                record={record}
                label={(channel, state) =>
                  `${t(($) => $.broadcasts.channels[channel])}: ${stateLabel(state)}`
                }
              />
            ),
          },
          {
            accessorKey: 'createdAt',
            header: t(($) => $.table.added),
            cell: ({ row: { original: record } }) => <RelativeTime value={record.createdAt} />,
          },
          {
            id: 'actions',
            header: t(($) => $.table.actions),
            meta: { type: 'actions' },
            cell: ({ row: { original: record } }) => (
              <RowActionsMenu>
                <MenuItemLink
                  leftSection={<IconEye size={16} />}
                  to={contactsDetailRoute.to}
                  params={{ workspaceId, contactId: record.id }}
                >
                  {t(($) => $.actions.view)}
                </MenuItemLink>
                <MenuItemLink
                  leftSection={<IconPencil size={16} />}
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
    </Stack>
  )
}
