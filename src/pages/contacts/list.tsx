import { Badge, Button, Group, Menu, Modal, Stack, Text } from '@mantine/core'
import { DataGrid, selectFilterFn } from '@mantine/data-grid'
import type { DataGridColumnDef } from '@mantine/data-grid'
import { useDisclosure } from '@mantine/hooks'
import { IconDownload, IconEye, IconPencil, IconUpload } from '@tabler/icons-react'
import { useQuery, useQueryClient } from '@tanstack/react-query'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'

import { ContactCsvExportModal } from '../../components/ContactCsvExportModal.tsx'
import { ContactProfileLink } from '../../components/ContactProfileLink.tsx'
import { CountryFlag } from '../../components/CountryFlag.tsx'
import { PagedTable } from '../../components/PagedTable.tsx'
import { AddSplitButton } from '../../components/PageHeader.tsx'
import { RelativeTime } from '../../components/RelativeTime.tsx'
import { RemoteAvatar } from '../../components/RemoteAvatar.tsx'
import { MenuItemLink } from '../../components/RouterLink.tsx'
import { RowActionsMenu } from '../../components/RowActionsMenu.tsx'
import { TableToolbarAction } from '../../components/TableRefresh.tsx'
import {
  siteContactsListQueryKey,
  siteTagsListOptions,
} from '../../generated/site/@tanstack/react-query.gen.ts'
import type {
  ChannelState,
  ChannelStateChannel,
  SiteContactListItem,
} from '../../generated/site/types.gen.ts'
import {
  zChannelState,
  zChannelStateChannel,
  zSiteTagsListQuery,
} from '../../generated/site/zod.gen.ts'
import { Route as contactsEditRoute } from '../../routes/workspaces/$workspaceId/contacts/$contactId/edit.tsx'
import { Route as contactsDetailRoute } from '../../routes/workspaces/$workspaceId/contacts/$contactId/index.tsx'
import { Route as contactsRoute } from '../../routes/workspaces/$workspaceId/contacts/index.tsx'
import { withPage } from '../../searchSchemas.ts'
import { maxPageSize } from '../../utils/bounds.ts'
import { contactFullName, contactIdentifier, contactName } from '../../utils/contactName.ts'
import { contactProfile } from '../../utils/contactProfile.ts'
import { countryOptions } from '../../utils/countries.ts'
import { contactsFilterQuery, contactsListQuery } from '../../utils/listQueries.ts'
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
    ...siteTagsListOptions({
      path: { workspaceId },
      query: { pageSize: maxPageSize(zSiteTagsListQuery) },
    }),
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

// The column of a Contact's Channel state on one Channel (ADR 0213), filtered by any of the states
// picked.
function channelStateColumn(
  channel: ChannelStateChannel,
  header: string,
  label: (state: ChannelState) => string,
): DataGridColumnDef<SiteContactListItem> {
  return {
    accessorKey: `${channel}State`,
    header,
    filterFn: selectFilterFn,
    cell: ({ row: { original: record } }) => {
      const state = record[`${channel}State`]
      return (
        <Badge variant="dot" color={channelStateColors[state]}>
          {label(state)}
        </Badge>
      )
    },
  }
}

export function ContactsListPage() {
  const queryClient = useQueryClient()
  const navigate = contactsRoute.useNavigate()
  const { t } = useTranslation()
  const { workspaceId } = contactsRoute.useParams()
  const search = contactsRoute.useSearch()
  const { importId } = search
  const [createOpened, { open: openCreate, close: closeCreate }] = useDisclosure(false)
  const [exportOpened, { open: openExport, close: closeExport }] = useDisclosure(false)
  // Importing a file is offered only with contacts:import (the API refuses everyone else).
  const { data: workspace } = useQuery(workspaceOptions(workspaceId))
  const contactActions = useContactActions(workspaceId)
  const showImport = (next: string | undefined) =>
    void navigate({ search: (prev) => ({ ...prev, importId: next }), replace: true })
  const stateLabel = (state: ChannelState) => t(($) => $.channelStates[state])
  const stateOptions = zChannelState.options.map((state) => ({
    value: state,
    label: stateLabel(state),
  }))

  return (
    <Stack flex={1}>
      <Modal
        opened={Boolean(importId)}
        onClose={() => {
          showImport(undefined)
          if (importId && importId !== 'new') {
            void queryClient.invalidateQueries({
              queryKey: siteContactsListQueryKey({ path: { workspaceId } }),
            })
          }
        }}
        size={importId === 'new' ? 'md' : 'xl'}
        title={t(($) => $.contactImports.uploadTitle)}
      >
        {importId &&
          (importId === 'new' ? (
            <ContactImportUpload workspaceId={workspaceId} onUploaded={showImport} />
          ) : (
            <ContactImportDetails workspaceId={workspaceId} importId={importId} />
          ))}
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
        options={contactsListQuery(workspaceId, search)}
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
                <Menu.Item leftSection={<IconUpload size={16} />} onClick={() => showImport('new')}>
                  {t(($) => $.contacts.importCsv)}
                </Menu.Item>
              )}
            </AddSplitButton>
          ),
          tableActions: can(workspace, 'contacts:export') && (
            <TableToolbarAction
              label={t(($) => $.contactCsvExport.action)}
              size="grid-toolbar"
              icon={<IconDownload size={16} />}
              onClick={openExport}
            />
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
        // The Tags are filtered by, not shown: a row stays one line.
        columnVisibility={{ tags: false }}
        rowClick={{ link: (record) => contactProfile(workspaceId, record.id) }}
        columns={[
          {
            // Who the Contact is in one cell: the name, with the email under it; a Contact
            // without a name shows its first identifier alone.
            accessorKey: 'email',
            header: t(($) => $.table.contact),
            cell: ({ row: { original: record } }) => {
              const fullName = contactFullName(record)
              const identifier = contactIdentifier(record)
              return (
                <Group gap="sm" wrap="nowrap">
                  <RemoteAvatar size="sm" name={contactName(record)} url={record.avatar} />
                  <Stack gap={0}>
                    <Text size="sm" fw={500}>
                      <ContactProfileLink workspaceId={workspaceId} contactId={record.id}>
                        {fullName || identifier || record.id}
                      </ContactProfileLink>
                    </Text>
                    {fullName && identifier ? (
                      <Text size="xs" c="dimmed">
                        {identifier}
                      </Text>
                    ) : null}
                  </Stack>
                </Group>
              )
            },
          },
          {
            accessorKey: 'tags',
            header: t(($) => $.table.tags),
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
              stateLabel,
            ),
          ),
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
