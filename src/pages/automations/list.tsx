import { Anchor, Button, Group, Menu, Stack } from '@mantine/core'
import { useDebouncedCallback, useDisclosure } from '@mantine/hooks'
import { IconSearch } from '@tabler/icons-react'
import { useNavigate } from '@tanstack/react-router'
import { useState } from 'react'
import type { MouseEvent, ReactNode } from 'react'
import { useTranslation } from 'react-i18next'

import { ArchiveViewControl } from '../../components/ArchiveViewControl.tsx'
import { draftState } from '../../components/draftState.ts'
import { EventActionName } from '../../components/EventActionName.tsx'
import { FilterTextInput, FilterSelect } from '../../components/FilterInputs.tsx'
import { PagedTable } from '../../components/PagedTable.tsx'
import { RelativeTime } from '../../components/RelativeTime.tsx'
import { RevenuePerRecipientFigure } from '../../components/RevenuePerRecipientFigure.tsx'
import { AnchorLink, MenuItemLink } from '../../components/RouterLink.tsx'
import { RowActionsMenu } from '../../components/RowActionsMenu.tsx'
import { ActiveTableFilters } from '../../components/TableFilters.tsx'
import {
  siteAutomationsPublishMutation,
  siteAutomationsArchiveMutation,
  siteAutomationsDeactivateMutation,
  siteAutomationsListOptions,
  siteAutomationsUnarchiveMutation,
} from '../../generated/site/@tanstack/react-query.gen.ts'
import { SiteAutomationsSort } from '../../generated/site/types.gen.ts'
import type { SiteAutomationResource, SortDirection } from '../../generated/site/types.gen.ts'
import { zSiteAutomationState } from '../../generated/site/zod.gen.ts'
import { useFormat } from '../../hooks/useFormat.ts'
import { useNotify } from '../../hooks/useNotify.ts'
import { useResourceMutation } from '../../hooks/useResourceMutation.ts'
import { Route as automationsEditRoute } from '../../routes/workspaces/$workspaceId/automations/$automationId/edit.tsx'
import { Route as automationsDetailRoute } from '../../routes/workspaces/$workspaceId/automations/$automationId/index.tsx'
import { Route as automationsRoute } from '../../routes/workspaces/$workspaceId/automations/index.tsx'
import { Route as settingsRoute } from '../../routes/workspaces/$workspaceId/settings/index.tsx'
import { withPage } from '../../searchSchemas.ts'
import { getApiErrorMessage, isPostalAddressRequiredError } from '../../utils/apiErrors.ts'
import { messageRevenueCells } from '../../utils/messageRevenue.ts'
import { AutomationStatusBadge } from './AutomationStatusBadge.tsx'
import { AutomationCreateModal } from './create.tsx'
import { usePublishReview } from './usePublishReview.tsx'

// The direction a column sorts in until the person turns it: by name A to Z, by creation the
// newest first.
const defaultDirection = (column: SiteAutomationsSort) =>
  column === SiteAutomationsSort.NAME ? 'asc' : 'desc'

// postalAddressRefusal is the toast message of a Publish refused for the missing postal address
// (ADR 0156): the API's message and a link to the setting. The toast is rendered outside the
// router, so the link runs the page's navigate rather than being a router link.
function postalAddressRefusal(props: { message: string; link: string; onOpen: () => void }) {
  return (
    <>
      {props.message}{' '}
      <Anchor component="button" fz="inherit" onClick={props.onOpen}>
        {props.link}
      </Anchor>
    </>
  )
}

export function AutomationsListPage() {
  const { t } = useTranslation()
  const { locale } = useFormat()
  const { workspaceId } = automationsRoute.useParams()
  const navigate = useNavigate()

  const notify = useNotify()
  const publishMutation = useResourceMutation({
    mutation: siteAutomationsPublishMutation(),
    successMessage: t(($) => $.notifications.automationPublished),
    errorTitle: t(($) => $.alerts.automationStatusErrorTitle),
    // A Publish refused for the missing postal address (ADR 0156) links to the setting, as the
    // editor's notice does.
    handleError: (error) => {
      if (!isPostalAddressRequiredError(error)) {
        return false
      }
      notify({
        outcome: 'error',
        title: t(($) => $.alerts.automationStatusErrorTitle),
        message: postalAddressRefusal({
          message: getApiErrorMessage(
            error,
            t(($) => $.notifications.errorMessage),
          ),
          link: t(($) => $.postalAddressNotice.link),
          onOpen: () => void navigate({ to: settingsRoute.to, params: { workspaceId } }),
        }),
      })
      return true
    },
  })

  // Publish from a row asks first with the review of the draft (ADR 0132) and the lint's warnings
  // of the version it arms (ADR 0188), which the confirmation reads: the list holds none.
  const publishReview = usePublishReview()

  const deactivateMutation = useResourceMutation({
    mutation: siteAutomationsDeactivateMutation(),
    successMessage: t(($) => $.notifications.automationDeactivated),
    errorTitle: t(($) => $.alerts.automationStatusErrorTitle),
  })

  const archiveMutation = useResourceMutation({
    mutation: siteAutomationsArchiveMutation(),
    successMessage: t(($) => $.notifications.automationArchived),
    errorTitle: t(($) => $.alerts.automationArchiveErrorTitle),
  })

  const unarchiveMutation = useResourceMutation({
    mutation: siteAutomationsUnarchiveMutation(),
    successMessage: t(($) => $.notifications.automationRestored),
    errorTitle: t(($) => $.alerts.automationRestoreErrorTitle),
  })

  const { archived = false, page, name, state, sort, direction } = automationsRoute.useSearch()
  const routeNavigate = automationsRoute.useNavigate()
  const [createOpened, { open: openCreate, close: closeCreate }] = useDisclosure(false)

  // The search field follows the URL when Back, forward or a link changes it, unless it already
  // shows that search (typing trims before it navigates).
  const [search, setSearch] = useState(name ?? '')
  const [seenName, setSeenName] = useState(name)
  if (name !== seenName) {
    setSeenName(name)
    if (search.trim() !== (name ?? '')) {
      setSearch(name ?? '')
    }
  }
  // A change of the view, a filter or the order changes only its own keys of the search and
  // starts again from the first page.
  type ListSearch = ReturnType<typeof automationsRoute.useSearch>
  const changeSearch = (patch: Partial<ListSearch>) =>
    void routeNavigate({
      search: (prev) => ({ ...prev, ...patch, page: undefined }),
      replace: true,
      viewTransition: false,
    })
  const applySearch = useDebouncedCallback((value: string) => {
    changeSearch({ name: value.trim() || undefined })
  }, 300)
  const filtered = Boolean(name || state)
  const clearDraft = () => {
    applySearch.cancel()
    setSearch('')
  }
  const clearFilters = () => {
    clearDraft()
    void routeNavigate({ search: {}, replace: true, viewTransition: false })
  }

  // The order on screen: the newest first unless the URL says otherwise, and by name A to Z
  // unless it says Z to A. The default order is the absent params, so the plain URL is the list.
  const column = sort ?? SiteAutomationsSort.CREATED_AT
  // A column picked anew starts in its own direction; the column already sorted by turns round.
  const changeSort = (nextColumn: string, nextDirection: SortDirection) => {
    const nextSort =
      nextColumn === SiteAutomationsSort.NAME
        ? SiteAutomationsSort.NAME
        : SiteAutomationsSort.CREATED_AT
    const turned = nextSort === column ? nextDirection : defaultDirection(nextSort)
    changeSearch({
      sort: nextSort === SiteAutomationsSort.CREATED_AT ? undefined : nextSort,
      direction: turned === defaultDirection(nextSort) ? undefined : turned,
    })
  }

  // A search or filter that matches nothing offers to clear it, not to create the first
  // automation; the archived view is another place, not the list to create in, so its empty state
  // invites nothing (docs/standards/ui.md, "Empty states").
  let empty: { title: string; action?: ReactNode } = {
    title: t(($) => $.automations.noRecords),
    action: (
      <Button variant="default" onClick={openCreate}>
        {t(($) => $.automations.addAutomation)}
      </Button>
    ),
  }
  if (filtered) {
    empty = {
      title: t(($) => $.automations.noMatches),
      action: (
        <Button variant="default" onClick={clearFilters}>
          {t(($) => $.table.clearFilter)}
        </Button>
      ),
    }
  } else if (archived) {
    empty = { title: t(($) => $.automations.noArchivedRecords) }
  }

  const listQuery = {
    archived,
    ...(name && { name }),
    ...(state && { state }),
    ...(sort && { sort }),
    ...(direction && { direction }),
  }

  // A row's actions in the order of docs/standards/ui.md: view, edit, the others. Publish and
  // Deactivate follow the detail page's DraftControls (draftState), so an active automation with
  // unpublished changes offers both. An automation is archived, never deleted (ADR 0100), and
  // Archive is undone by Restore, so no action is red; an archived one is read-only until then.
  const rowActions = (record: SiteAutomationResource) => {
    const path = { workspaceId, id: record.id }
    if (record.archivedAt) {
      return (
        <Menu.Item onClick={() => unarchiveMutation.mutate({ path })}>
          {t(($) => $.actions.unarchive)}
        </Menu.Item>
      )
    }
    const { publishable } = draftState({
      active: record.status === 'active',
      hasLive: record.live !== null,
      hasDraft: record.draft !== null,
      dirty: false,
    })
    const params = { workspaceId, automationId: record.id }
    return (
      <>
        <MenuItemLink to={automationsDetailRoute.to} params={params}>
          {t(($) => $.actions.view)}
        </MenuItemLink>
        <MenuItemLink to={automationsEditRoute.to} params={params}>
          {t(($) => $.actions.edit)}
        </MenuItemLink>
        {publishable ? (
          <Menu.Item
            onClick={() =>
              publishReview.review({
                automationId: record.id,
                publish: () =>
                  publishMutation.mutate({ path, body: { revision: record.revision } }),
              })
            }
          >
            {t(($) => $.automations.publish)}
          </Menu.Item>
        ) : null}
        {record.status === 'active' ? (
          <Menu.Item onClick={() => deactivateMutation.mutate({ path })}>
            {t(($) => $.automations.deactivate)}
          </Menu.Item>
        ) : null}
        <Menu.Item onClick={() => archiveMutation.mutate({ path })}>
          {t(($) => $.actions.archive)}
        </Menu.Item>
      </>
    )
  }

  return (
    <Stack flex={1}>
      <AutomationCreateModal opened={createOpened} onClose={closeCreate} />
      {publishReview.modal}
      <PagedTable
        page={page}
        onPageChange={(next) =>
          void routeNavigate({ search: withPage(next), viewTransition: false })
        }
        options={(query) =>
          siteAutomationsListOptions({ path: { workspaceId }, query: { ...query, ...listQuery } })
        }
        loadErrorTitle={t(($) => $.alerts.automationLoadErrorTitle)}
        collection={t(($) => $.nav.automations)}
        pageHeader={{
          actions: <Button onClick={openCreate}>{t(($) => $.automations.addAutomation)}</Button>,
          view: (
            <ArchiveViewControl
              archived={archived}
              onChange={(next) => changeSearch({ archived: next || undefined })}
            />
          ),
          toolbar: state && (
            <ActiveTableFilters
              filters={[
                {
                  key: 'state',
                  label: t(($) => $.table.activeFilter, {
                    label: t(($) => $.automations.statusLabel),
                    value: t(($) => $.automations.state[state]),
                  }),
                  onRemove: () => changeSearch({ state: undefined }),
                },
              ]}
            />
          ),
          draft: search,
          onClearDraft: clearDraft,
          search: (
            <FilterTextInput
              value={search}
              onChange={(event) => {
                setSearch(event.currentTarget.value)
                applySearch(event.currentTarget.value)
              }}
              placeholder={t(($) => $.automations.searchPlaceholder)}
              leftSection={<IconSearch size={16} />}
            />
          ),
        }}
        sort={{
          column,
          direction: direction ?? defaultDirection(column),
          onChange: changeSort,
        }}
        empty={empty}
        onRowClick={(record) =>
          void navigate({
            to: automationsDetailRoute.to,
            params: { workspaceId, automationId: record.id },
          })
        }
        columns={[
          {
            accessor: SiteAutomationsSort.NAME,
            title: t(($) => $.automations.nameLabel),
            sortable: true,
            // The name is the link to the automation, so it is reachable by keyboard and opens in
            // a new tab; it looks like the row's text, not underlined even on hover, since the whole row opens it. The link keeps
            // the row's own click from navigating a second time.
            render: (record) => (
              <AnchorLink
                inherit
                c="inherit"
                fw={500}
                underline="never"
                to={automationsDetailRoute.to}
                params={{ workspaceId, automationId: record.id }}
                onClick={(event: MouseEvent) => event.stopPropagation()}
              >
                {record.name}
              </AnchorLink>
            ),
          },
          {
            accessor: 'status',
            title: t(($) => $.automations.statusLabel),
            filter: (
              <FilterSelect
                comboboxProps={{ withinPortal: false }}
                w={180}
                clearable
                aria-label={t(($) => $.automations.stateFilter)}
                placeholder={t(($) => $.automations.stateAll)}
                data={zSiteAutomationState.options.map((value) => ({
                  value,
                  label: t(($) => $.automations.state[value]),
                }))}
                value={state ?? null}
                onChange={(next) =>
                  changeSearch({
                    state: zSiteAutomationState
                      .optional()
                      .catch(undefined)
                      .parse(next ?? undefined),
                  })
                }
              />
            ),
            filtering: Boolean(state),
            filterButtonLabel: t(($) => $.automations.stateFilter),
            render: (record) => <AutomationStatusBadge automation={record} withDraftDetails />,
          },
          {
            accessor: 'trigger',
            title: t(($) => $.automations.triggerColumn),
            // What enrolls Contacts: the live version's Trigger, or the draft's before publishing.
            render: (record) => {
              const trigger = (record.live ?? record.draft)?.trigger
              if (trigger === undefined) {
                return '-'
              }
              return trigger.kind === 'event' ? (
                <EventActionName action={trigger.action} />
              ) : (
                t(($) => $.automations.triggerOnDate)
              )
            },
          },
          {
            accessor: 'orders',
            title: t(($) => $.messageRevenue.orders),
            textAlign: 'right',
            render: (record) => messageRevenueCells(record.revenue, locale).orders,
          },
          {
            accessor: 'revenue',
            title: t(($) => $.messageRevenue.revenue),
            textAlign: 'right',
            render: (record) => messageRevenueCells(record.revenue, locale).revenue,
          },
          {
            accessor: 'revenuePerRecipient',
            title: t(($) => $.messageRevenue.perRecipient),
            textAlign: 'right',
            render: (record) =>
              record.revenuePerRecipient === undefined ? (
                '-'
              ) : (
                <RevenuePerRecipientFigure figure={record.revenuePerRecipient} />
              ),
          },
          {
            accessor: SiteAutomationsSort.CREATED_AT,
            title: t(($) => $.automations.createdLabel),
            sortable: true,
            render: (record) => <RelativeTime value={record.createdAt} />,
          },
          {
            accessor: 'actions',
            title: t(($) => $.table.actions),
            render: (record) => (
              <Group justify="flex-end">
                <RowActionsMenu>{rowActions(record)}</RowActionsMenu>
              </Group>
            ),
          },
        ]}
      />
    </Stack>
  )
}
