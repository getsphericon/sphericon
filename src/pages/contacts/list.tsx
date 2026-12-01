import { Button, CloseButton, Group, Menu, Modal, Stack, Text } from '@mantine/core'
import { useDebouncedCallback, useDisclosure } from '@mantine/hooks'
import {
  IconDownload,
  IconEye,
  IconPencil,
  IconPlus,
  IconSearch,
  IconUpload,
} from '@tabler/icons-react'
import { useQuery, useQueryClient } from '@tanstack/react-query'
import { useNavigate } from '@tanstack/react-router'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'

import { ContactCsvExportModal } from '../../components/ContactCsvExportModal.tsx'
import { ContactProfileLink } from '../../components/ContactProfileLink.tsx'
import { CountryFlag } from '../../components/CountryFlag.tsx'
import { FilterTextInput, FilterSelect } from '../../components/FilterInputs.tsx'
import { PagedTable } from '../../components/PagedTable.tsx'
import { AddMenu } from '../../components/PageHeader.tsx'
import { RelativeTime } from '../../components/RelativeTime.tsx'
import { RemoteAvatar } from '../../components/RemoteAvatar.tsx'
import { MenuItemLink } from '../../components/RouterLink.tsx'
import { RowActionsMenu } from '../../components/RowActionsMenu.tsx'
import { ActiveTableFilters } from '../../components/TableFilters.tsx'
import { TableToolbarAction } from '../../components/TableRefresh.tsx'
import {
  siteContactsListOptions,
  siteContactsListQueryKey,
  siteTagsListOptions,
} from '../../generated/site/@tanstack/react-query.gen.ts'
import { zSiteTagsListQuery } from '../../generated/site/zod.gen.ts'
import { Route as contactsEditRoute } from '../../routes/workspaces/$workspaceId/contacts/$contactId/edit.tsx'
import { Route as contactsDetailRoute } from '../../routes/workspaces/$workspaceId/contacts/$contactId/index.tsx'
import { Route as contactsRoute } from '../../routes/workspaces/$workspaceId/contacts/index.tsx'
import { withPage } from '../../searchSchemas.ts'
import { maxPageSize } from '../../utils/bounds.ts'
import { contactFullName, contactIdentifier, contactName } from '../../utils/contactName.ts'
import { countryOptions } from '../../utils/countries.ts'
import { can } from '../../utils/permissions.ts'
import { workspaceOptions } from '../../utils/workspace.ts'
import { ContactActionItems } from './ContactActionItems.tsx'
import { ContactImportDetails } from './importPage.tsx'
import { ContactImportUpload } from './importUpload.tsx'
import { ContactCreateModal } from './resource.tsx'
import { useContactActions } from './useContactActions.ts'

// The Workspace's Tags to filter by (the first hundred). The Tag in the URL is always an option, so a link to a Tag
// the first page of Tags misses still shows what it filters by.
function TagFilter({
  workspaceId,
  value,
  onChange,
}: {
  workspaceId: string
  value: string | undefined
  onChange: (next: string | undefined) => void
}) {
  const { t } = useTranslation()
  // Fetched once the dropdown first opens: a list read for its contacts needs no Tags.
  const [opened, setOpened] = useState(false)
  const tags = useQuery({
    ...siteTagsListOptions({
      path: { workspaceId },
      query: { pageSize: maxPageSize(zSiteTagsListQuery) },
    }),
    enabled: opened,
  })
  const names = (tags.data?.items ?? []).map((item) => item.name)
  const data = value && !names.includes(value) ? [value, ...names] : names
  return (
    <FilterSelect
      searchable
      clearable
      data={data}
      value={value ?? null}
      onChange={(next) => onChange(next ?? undefined)}
      onDropdownOpen={() => setOpened(true)}
      placeholder={t(($) => $.table.filterByTag)}
    />
  )
}

// The country picker in the Country column header.
function CountryFilter({
  value,
  onChange,
}: {
  value: string | undefined
  onChange: (next: string | undefined) => void
}) {
  const { t } = useTranslation()
  return (
    <FilterSelect
      w={240}
      searchable
      clearable
      data={countryOptions}
      value={value ?? null}
      onChange={(next) => onChange(next ?? undefined)}
      placeholder={t(($) => $.contacts.countryFilter)}
      leftSection={value ? <CountryFlag code={value} /> : null}
      // Inside the filter popover: a portalled dropdown would count as a click outside.
      comboboxProps={{ withinPortal: false }}
    />
  )
}

export function ContactsListPage() {
  const queryClient = useQueryClient()
  const pageNavigate = contactsRoute.useNavigate()
  const { t } = useTranslation()
  const { workspaceId } = contactsRoute.useParams()
  const { email, tag, country, page, importId } = contactsRoute.useSearch()
  const navigate = useNavigate({ from: contactsRoute.fullPath })
  const [createOpened, { open: openCreate, close: closeCreate }] = useDisclosure(false)
  const [exportOpened, { open: openExport, close: closeExport }] = useDisclosure(false)
  // Importing a file is offered only with contacts:import (the API refuses everyone else).
  const { data: workspace } = useQuery(workspaceOptions(workspaceId))
  const contactActions = useContactActions(workspaceId)
  const [search, setSearch] = useState(email ?? '')
  // Back/forward or a link changes the URL search: the field follows it, unless it already
  // shows that search (typing trims before it navigates).
  const [seenEmail, setSeenEmail] = useState(email)
  if (email !== seenEmail) {
    setSeenEmail(email)
    if (search.trim() !== (email ?? '')) {
      setSearch(email ?? '')
    }
  }
  // A filter changes only its own key of the search and starts again from the first page.
  const setFilter = (patch: {
    email?: string | undefined
    tag?: string | undefined
    country?: string | undefined
  }) => void navigate({ search: (prev) => ({ ...prev, ...patch, page: undefined }), replace: true })
  const applySearch = useDebouncedCallback((value: string) => {
    setFilter({ email: value.trim() || undefined })
  }, 300)
  const showImport = (next: string | undefined) =>
    void pageNavigate({ search: (prev) => ({ ...prev, importId: next }), replace: true })
  const filtered = Boolean(email || tag || country)
  const clearDraft = () => {
    applySearch.cancel()
    setSearch('')
  }
  const clearFilters = () => {
    clearDraft()
    void pageNavigate({ search: {}, replace: true, viewTransition: false })
  }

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
        opened={exportOpened}
        onClose={closeExport}
      />
      <PagedTable
        page={page}
        onPageChange={(next) =>
          void pageNavigate({ search: withPage(next), viewTransition: false })
        }
        options={(query) =>
          siteContactsListOptions({
            path: { workspaceId },
            query: {
              ...query,
              ...(email ? { email } : {}),
              ...(tag ? { tag } : {}),
              ...(country ? { country } : {}),
            },
          })
        }
        loadErrorTitle={t(($) => $.alerts.loadErrorTitle)}
        collection={t(($) => $.nav.contacts)}
        pageHeader={{
          add: (
            <AddMenu label={t(($) => $.contacts.addContacts)}>
              <Menu.Item leftSection={<IconPlus size={16} />} onClick={openCreate}>
                {t(($) => $.contacts.addManually)}
              </Menu.Item>
              {can(workspace, 'contacts:import') && (
                <Menu.Item leftSection={<IconUpload size={16} />} onClick={() => showImport('new')}>
                  {t(($) => $.contacts.importCsv)}
                </Menu.Item>
              )}
            </AddMenu>
          ),
          tableActions: can(workspace, 'contacts:export') && (
            <TableToolbarAction
              label={t(($) => $.contactCsvExport.action)}
              icon={<IconDownload size={16} />}
              onClick={openExport}
            />
          ),
          search: (
            <Group gap="xs" wrap="nowrap">
              <FilterTextInput
                value={search}
                onChange={(event) => {
                  setSearch(event.currentTarget.value)
                  applySearch(event.currentTarget.value)
                }}
                placeholder={t(($) => $.contacts.searchPlaceholder)}
                leftSection={<IconSearch size={14} />}
                rightSection={
                  search && (
                    <CloseButton
                      size="sm"
                      aria-label={t(($) => $.contacts.clearEmailSearch)}
                      onClick={() => {
                        applySearch.cancel()
                        setSearch('')
                        setFilter({ email: undefined })
                      }}
                    />
                  )
                }
              />
              <TagFilter
                workspaceId={workspaceId}
                value={tag}
                onChange={(next) => setFilter({ tag: next })}
              />
            </Group>
          ),
          draft: search,
          onClearDraft: clearDraft,
          toolbar: country && (
            <ActiveTableFilters
              filters={[
                {
                  key: 'country',
                  label: t(($) => $.table.activeFilter, {
                    label: t(($) => $.contacts.countryFilter),
                    value:
                      countryOptions.find((option) => option.value === country)?.label ?? country,
                  }),
                  onRemove: () => setFilter({ country: undefined }),
                },
              ]}
            />
          ),
        }}
        // A search or filter that matches nothing is not an empty Workspace: it offers to clear the
        // filter, not to create the first contact.
        empty={
          filtered
            ? {
                title: t(($) => $.contacts.noMatches),
                action: (
                  <Button variant="default" onClick={clearFilters}>
                    {t(($) => $.table.clearFilter)}
                  </Button>
                ),
              }
            : {
                title: t(($) => $.contacts.noRecords),
                action: (
                  <Button variant="default" onClick={openCreate}>
                    {t(($) => $.contacts.addContact)}
                  </Button>
                ),
              }
        }
        onRowClick={(record) =>
          void navigate({
            to: contactsDetailRoute.to,
            params: { workspaceId, contactId: record.id },
          })
        }
        columns={[
          {
            // Who the Contact is in one cell: the name, with the email under it; a Contact
            // without a name shows its first identifier alone.
            accessor: 'email',
            title: t(($) => $.table.contact),
            render: (record) => {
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
            accessor: 'country',
            title: t(($) => $.table.country),
            filter: (
              <CountryFilter value={country} onChange={(next) => setFilter({ country: next })} />
            ),
            filterButtonLabel: t(($) => $.table.filterByCountry),
            filtering: Boolean(country),
            render: (record) => (record.country ? <CountryFlag code={record.country} /> : '-'),
          },
          {
            accessor: 'createdAt',
            title: t(($) => $.table.added),
            render: (record) => <RelativeTime value={record.createdAt} />,
          },
          {
            accessor: 'actions',
            title: t(($) => $.table.actions),
            render: (record) => (
              <Group justify="flex-end">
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
              </Group>
            ),
          },
        ]}
      />
    </Stack>
  )
}
