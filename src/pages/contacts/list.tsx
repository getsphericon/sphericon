import { Button, CloseButton, Group, Menu, Modal, Stack, Text } from '@mantine/core'
import { useDisclosure } from '@mantine/hooks'
import { IconDownload, IconEye, IconPencil, IconSearch, IconUpload } from '@tabler/icons-react'
import { useQuery, useQueryClient } from '@tanstack/react-query'
import { useNavigate } from '@tanstack/react-router'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import { z } from 'zod'

import { ContactCsvExportModal } from '../../components/ContactCsvExportModal.tsx'
import { ContactProfileLink } from '../../components/ContactProfileLink.tsx'
import { CountryFlag } from '../../components/CountryFlag.tsx'
import { FilterMultiSelect, FilterSelect, FilterTextInput } from '../../components/FilterInputs.tsx'
import { PagedTable } from '../../components/PagedTable.tsx'
import { AddSplitButton } from '../../components/PageHeader.tsx'
import { RelativeTime } from '../../components/RelativeTime.tsx'
import { RemoteAvatar } from '../../components/RemoteAvatar.tsx'
import { MenuItemLink } from '../../components/RouterLink.tsx'
import { RowActionsMenu } from '../../components/RowActionsMenu.tsx'
import { ActiveTableFilters } from '../../components/TableFilters.tsx'
import { TableToolbarAction } from '../../components/TableRefresh.tsx'
import { useTableSearch } from '../../components/useTableSearch.tsx'
import {
  siteAutomationsGetOptions,
  siteAutomationsListOptions,
  siteContactsListQueryKey,
  siteTagsListOptions,
} from '../../generated/site/@tanstack/react-query.gen.ts'
import type {
  ChannelState,
  ChannelStateChannel,
  SendingSourceKind,
} from '../../generated/site/types.gen.ts'
import {
  zChannelState,
  zSiteAutomationsListQuery,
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
import type { ContactsSearch } from '../../utils/listQueries.ts'
import { contactsFilterQuery, contactsListQuery } from '../../utils/listQueries.ts'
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

// The states a picker's values name; none picked is no filter.
const pickedStates = (values: string[]) => {
  const states = z.array(zChannelState).catch([]).parse(values)
  return states.length > 0 ? states : undefined
}

// The Channel state picker of one Channel, beside the Tag: a Contact matches any of the states
// picked (ADR 0213), so "opted out or suppressed" is one filter.
function ChannelStateFilter({
  channel,
  value,
  onChange,
}: {
  channel: ChannelStateChannel
  value: ChannelState[] | undefined
  onChange: (next: ChannelState[] | undefined) => void
}) {
  const { t } = useTranslation()
  return (
    <FilterMultiSelect
      clearable
      data={zChannelState.options.map((state) => ({
        value: state,
        label: t(($) => $.channelStates[state]),
      }))}
      value={value ?? []}
      onChange={(next) => onChange(pickedStates(next))}
      placeholder={t(($) => $.contacts.channelStateFilters[channel])}
    />
  )
}

// The URL's fields of the source a picker value names: `everything` or `broadcasts`, or else an
// Automation's id; no value is no filter.
const optedOutOfPatch = (
  value: string | null,
): Pick<ContactsSearch, 'emailOptedOutOf' | 'emailOptedOutOfAutomationId'> => {
  if (value === 'everything' || value === 'broadcasts') {
    return { emailOptedOutOf: value, emailOptedOutOfAutomationId: undefined }
  }
  return value === null
    ? { emailOptedOutOf: undefined, emailOptedOutOfAutomationId: undefined }
    : { emailOptedOutOf: 'automation', emailOptedOutOfAutomationId: value }
}

// The "Opted out of" picker: everything, all Broadcasts, or an Automation by name, archived ones
// included, matched exactly. Its value is the URL's own, an Automation's id or else the kind, so
// no text form of the contract is built here. The Automations are fetched once the dropdown first
// opens; the Automation of the URL, until they list it, is read by its id, so its name shows
// without them.
function OptedOutOfFilter({
  workspaceId,
  kind,
  automationId,
  onChange,
}: {
  workspaceId: string
  kind: SendingSourceKind | undefined
  automationId: string | undefined
  onChange: (patch: ReturnType<typeof optedOutOfPatch>) => void
}) {
  const { t } = useTranslation()
  const [opened, setOpened] = useState(false)
  const pageSize = maxPageSize(zSiteAutomationsListQuery)
  const live = useQuery({
    ...siteAutomationsListOptions({ path: { workspaceId }, query: { pageSize } }),
    enabled: opened,
  })
  const archived = useQuery({
    ...siteAutomationsListOptions({ path: { workspaceId }, query: { pageSize, archived: true } }),
    enabled: opened,
  })
  const rows = [...(live.data?.items ?? []), ...(archived.data?.items ?? [])]
  const listed = rows.some((row) => row.id === automationId)
  const picked = useQuery({
    ...siteAutomationsGetOptions({ path: { workspaceId, id: automationId ?? '' } }),
    enabled: automationId !== undefined && !listed,
  })
  if (picked.data && !listed) {
    rows.push(picked.data)
  }
  const data = [
    { value: 'everything', label: t(($) => $.contacts.sendingSourceEverything) },
    { value: 'broadcasts', label: t(($) => $.contacts.sendingSourceBroadcasts) },
    ...rows.map(({ id, name, archivedAt }) => ({
      value: id,
      label: archivedAt ? t(($) => $.contacts.archivedAutomation, { name }) : name,
    })),
  ]
  return (
    <FilterSelect
      w={200}
      searchable
      clearable
      data={data}
      value={automationId ?? kind ?? null}
      onChange={(next) => onChange(optedOutOfPatch(next))}
      onDropdownOpen={() => setOpened(true)}
      placeholder={t(($) => $.contacts.optedOutOfFilter)}
    />
  )
}

export function ContactsListPage() {
  const queryClient = useQueryClient()
  const pageNavigate = contactsRoute.useNavigate()
  const { t } = useTranslation()
  const { workspaceId } = contactsRoute.useParams()
  const search = contactsRoute.useSearch()
  const {
    email,
    tag,
    country,
    emailState,
    smsState,
    telegramState,
    emailOptedOutOf,
    emailOptedOutOfAutomationId,
    importId,
  } = search
  const consentFiltered = [emailState, smsState, telegramState, emailOptedOutOf].some(
    (filter) => filter !== undefined,
  )
  const navigate = useNavigate({ from: contactsRoute.fullPath })
  const [createOpened, { open: openCreate, close: closeCreate }] = useDisclosure(false)
  const [exportOpened, { open: openExport, close: closeExport }] = useDisclosure(false)
  // Importing a file is offered only with contacts:import (the API refuses everyone else).
  const { data: workspace } = useQuery(workspaceOptions(workspaceId))
  const contactActions = useContactActions(workspaceId)
  // A filter changes only its own key of the search and starts again from the first page.
  const setFilter = (patch: ContactsSearch) =>
    void navigate({ search: (prev) => ({ ...prev, ...patch, page: 1 }), replace: true })
  const searchPlaceholder = t(($) => $.contacts.searchPlaceholder)
  const textFilter = useTableSearch(email, searchPlaceholder, (value) =>
    setFilter({ email: value }),
  )
  const showImport = (next: string | undefined) =>
    void pageNavigate({ search: (prev) => ({ ...prev, importId: next }), replace: true })
  const clearFilters = () => {
    textFilter.header.onClearDraft()
    void pageNavigate({ search: {}, replace: true })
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
        filter={contactsFilterQuery(search)}
        opened={exportOpened}
        onClose={closeExport}
      />
      <PagedTable
        onPageChange={(next) => void pageNavigate({ search: withPage(next) })}
        options={contactsListQuery(workspaceId, search)}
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
              icon={<IconDownload size={16} />}
              onClick={openExport}
            />
          ),
          search: (
            <Group gap="xs" wrap="nowrap">
              <FilterTextInput
                {...textFilter.field}
                placeholder={searchPlaceholder}
                leftSection={<IconSearch size={14} />}
                rightSection={
                  textFilter.field.value && (
                    <CloseButton
                      size="sm"
                      aria-label={t(($) => $.contacts.clearEmailSearch)}
                      onClick={textFilter.clear}
                    />
                  )
                }
              />
              <TagFilter
                workspaceId={workspaceId}
                value={tag}
                onChange={(next) => setFilter({ tag: next })}
              />
              <ChannelStateFilter
                channel="email"
                value={emailState}
                onChange={(next) => setFilter({ emailState: next })}
              />
              <ChannelStateFilter
                channel="sms"
                value={smsState}
                onChange={(next) => setFilter({ smsState: next })}
              />
              <ChannelStateFilter
                channel="telegram"
                value={telegramState}
                onChange={(next) => setFilter({ telegramState: next })}
              />
              <OptedOutOfFilter
                workspaceId={workspaceId}
                kind={emailOptedOutOf}
                automationId={emailOptedOutOfAutomationId}
                onChange={setFilter}
              />
            </Group>
          ),
          draft: textFilter.header.draft,
          onClearDraft: textFilter.header.onClearDraft,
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
          email || tag || country || consentFiltered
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
        rowClick={{ link: (record) => contactProfile(workspaceId, record.id) }}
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
