import {
  Badge,
  Button,
  CloseButton,
  Group,
  Pill,
  Select,
  Stack,
  Text,
  TextInput,
} from '@mantine/core'
import { useDebouncedCallback, useDisclosure } from '@mantine/hooks'
import { IconSearch } from '@tabler/icons-react'
import { useQuery } from '@tanstack/react-query'
import { useNavigate } from '@tanstack/react-router'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'

import { ContactCsvExportModal } from '../../components/ContactCsvExportModal.tsx'
import { ContactProfileLink } from '../../components/ContactProfileLink.tsx'
import { CountryFlag } from '../../components/CountryFlag.tsx'
import { PagedTable } from '../../components/PagedTable.tsx'
import { RelativeTime } from '../../components/RelativeTime.tsx'
import { RemoteAvatar } from '../../components/RemoteAvatar.tsx'
import { ButtonLink, MenuItemLink } from '../../components/RouterLink.tsx'
import { RowActionsMenu } from '../../components/RowActionsMenu.tsx'
import {
  siteContactsListOptions,
  siteTagsListOptions,
} from '../../generated/site/@tanstack/react-query.gen.ts'
import { zSiteTagsListQuery } from '../../generated/site/zod.gen.ts'
import { Route as contactsEditRoute } from '../../routes/workspaces/$workspaceId/contacts/$contactId/edit.tsx'
import { Route as contactsDetailRoute } from '../../routes/workspaces/$workspaceId/contacts/$contactId/index.tsx'
import { Route as importRoute } from '../../routes/workspaces/$workspaceId/contacts/import.tsx'
import { Route as contactsRoute } from '../../routes/workspaces/$workspaceId/contacts/index.tsx'
import { withPage } from '../../searchSchemas.ts'
import { maxPageSize } from '../../utils/bounds.ts'
import { contactFullName, contactIdentifier, contactName } from '../../utils/contactName.ts'
import { countryOptions } from '../../utils/countries.ts'
import { can } from '../../utils/permissions.ts'
import { workspaceOptions } from '../../utils/workspace.ts'
import { ContactCreateModal } from './resource.tsx'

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
    <Select
      w={240}
      searchable
      clearable
      data={data}
      value={value ?? null}
      onChange={(next) => onChange(next ?? undefined)}
      onDropdownOpen={() => setOpened(true)}
      label={t(($) => $.contacts.tagFilter)}
      // Inside the filter popover: a portalled dropdown would count as a click outside.
      comboboxProps={{ withinPortal: false }}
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
    <Select
      w={240}
      searchable
      clearable
      data={countryOptions}
      value={value ?? null}
      onChange={(next) => onChange(next ?? undefined)}
      label={t(($) => $.contacts.countryFilter)}
      leftSection={value ? <CountryFlag code={value} /> : null}
      // Inside the filter popover: a portalled dropdown would count as a click outside.
      comboboxProps={{ withinPortal: false }}
    />
  )
}

function ActiveContactFilters({
  country,
  tag,
  onRemove,
  onClear,
}: {
  country: string | undefined
  tag: string | undefined
  onRemove: (field: 'country' | 'tag') => void
  onClear: () => void
}) {
  const { t } = useTranslation()
  const filters = [
    {
      field: 'country',
      label: t(($) => $.contacts.countryFilter),
      value: countryOptions.find((option) => option.value === country)?.label ?? country,
    },
    { field: 'tag', label: t(($) => $.contacts.tagFilter), value: tag },
  ] as const
  return (
    <Group gap="xs">
      {filters.map(
        ({ field, label, value }) =>
          value && (
            <Pill
              key={field}
              withRemoveButton
              onRemove={() => onRemove(field)}
              removeButtonProps={{
                tabIndex: 0,
                'aria-hidden': false,
                'aria-label': t(($) => $.contacts.removeActiveFilter, { label, value }),
              }}
            >
              {t(($) => $.contacts.activeFilter, { label, value })}
            </Pill>
          ),
      )}
      <Button variant="subtle" size="compact-sm" onClick={onClear}>
        {t(($) => $.contacts.clearFilters)}
      </Button>
    </Group>
  )
}

export function ContactsListPage() {
  const pageNavigate = contactsRoute.useNavigate()
  const { t } = useTranslation()
  const { workspaceId } = contactsRoute.useParams()
  const { email, tag, country, page } = contactsRoute.useSearch()
  const navigate = useNavigate({ from: contactsRoute.fullPath })
  const [createOpened, { open: openCreate, close: closeCreate }] = useDisclosure(false)
  const [exportOpened, { open: openExport, close: closeExport }] = useDisclosure(false)
  // Importing a file is offered only with contacts:import (the API refuses everyone else).
  const { data: workspace } = useQuery(workspaceOptions(workspaceId))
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
  const filtered = Boolean(email || tag || country)
  const clearFilters = () => {
    applySearch.cancel()
    setSearch('')
    setFilter({ email: undefined, tag: undefined, country: undefined })
  }

  return (
    <Stack flex={1}>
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
          actions: (
            <Group gap="xs">
              {/* The bulk export is offered only with contacts:export, which the server checks too. */}
              {can(workspace, 'contacts:export') ? (
                <Button variant="default" onClick={openExport}>
                  {t(($) => $.contactCsvExport.action)}
                </Button>
              ) : null}
              {can(workspace, 'contacts:import') ? (
                <ButtonLink variant="default" to={importRoute.to} params={{ workspaceId }}>
                  {t(($) => $.contacts.importContacts)}
                </ButtonLink>
              ) : null}
              <Button onClick={openCreate}>{t(($) => $.contacts.addContact)}</Button>
            </Group>
          ),
          toolbar: (
            <TextInput
              value={search}
              onChange={(event) => {
                setSearch(event.currentTarget.value)
                applySearch(event.currentTarget.value)
              }}
              placeholder={t(($) => $.contacts.searchPlaceholder)}
              aria-label={t(($) => $.contacts.searchPlaceholder)}
              leftSection={<IconSearch size={16} />}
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
          ),
          activeFilters: (country || tag) && (
            <ActiveContactFilters
              country={country}
              tag={tag}
              onRemove={(field) => setFilter({ [field]: undefined })}
              onClear={clearFilters}
            />
          ),
        }}
        // A search or filter that matches nothing is not an empty Workspace: it offers to clear the
        // filter, not to create the first contact.
        empty={
          filtered
            ? {
                title: t(($) => $.contacts.noMatches),
                action: !country && !tag && (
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
            accessor: 'tags',
            title: t(($) => $.table.tags),
            filter: (
              <TagFilter
                workspaceId={workspaceId}
                value={tag}
                onChange={(next) => setFilter({ tag: next })}
              />
            ),
            filterButtonLabel: t(($) => $.table.filterByTag),
            filtering: Boolean(tag),
            render: (record) => (
              <Group gap={4}>
                {record.tags.map((name) => (
                  <Badge key={name} variant="light" size="sm">
                    {name}
                  </Badge>
                ))}
              </Group>
            ),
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
                    to={contactsDetailRoute.to}
                    params={{ workspaceId, contactId: record.id }}
                  >
                    {t(($) => $.actions.view)}
                  </MenuItemLink>
                  <MenuItemLink
                    to={contactsEditRoute.to}
                    params={{ workspaceId, contactId: record.id }}
                  >
                    {t(($) => $.actions.edit)}
                  </MenuItemLink>
                </RowActionsMenu>
              </Group>
            ),
          },
        ]}
      />
    </Stack>
  )
}
