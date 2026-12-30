import { Menu } from '@mantine/core'
import { DataGrid, selectFilterFn } from '@mantine/data-grid'
import { IconChartBar } from '@tabler/icons-react'
import { linkOptions, Outlet } from '@tanstack/react-router'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'

import { Icon } from '../../components/Icon.tsx'
import { PagedTable } from '../../components/PagedTable.tsx'
import { AddButtonLink, EmptyAddLink } from '../../components/PageHeader.tsx'
import { RowActionsMenu } from '../../components/RowActionsMenu.tsx'
import { RowLink } from '../../components/RowLink.tsx'
import { SiteOnsiteFormPurpose as zSiteOnsiteFormPurpose } from '../../generated/site-orval/forms.ts'
import { SiteOnsiteFormsSort, SortDirection } from '../../generated/site-orval/models.ts'
import type { SiteOnsiteFormListItem } from '../../generated/site-orval/models.ts'
import { getSiteOnsiteFormsListQueryOptions } from '../../generated/site-orval/site-on-site-forms/site-on-site-forms.ts'
import { useFormat } from '../../hooks/useFormat.ts'
import { Route as listRoute } from '../../routes/workspaces/$workspaceId/onsite-forms.tsx'
import { Route as newRoute } from '../../routes/workspaces/$workspaceId/onsite-forms/new.tsx'
import { Route as detailRoute } from '../../routes/workspaces/$workspaceId/onsite-forms_/$onsiteFormId/index.tsx'
import { withPage } from '../../searchSchemas.ts'
import { onsiteFormsListParams } from '../../utils/listParams.ts'
import { FormLifecycleActions } from './actions.tsx'
import { OnsiteFormReportModal } from './report.tsx'
import { FormFormat, FormPriority, FormPurpose, FormStatus } from './state.tsx'

export function OnsiteFormsListPage() {
  const { t } = useTranslation()
  const { formatNumber, formatPercent } = useFormat()
  const [reportForm, setReportForm] = useState<SiteOnsiteFormListItem | null>(null)
  const { workspaceId } = listRoute.useParams()
  const search = listRoute.useSearch()
  const navigate = listRoute.useNavigate()
  const detail = (form: SiteOnsiteFormListItem) =>
    linkOptions({ to: detailRoute.to, params: { workspaceId, onsiteFormId: form.id } })

  // The high ones first until the person turns the column, and the newest first once they take the
  // order off again.
  const changeSort = (direction: SortDirection | undefined) =>
    void navigate({
      search: (prev) => ({
        ...prev,
        sort: direction && SiteOnsiteFormsSort.priority,
        direction: direction === SortDirection.asc ? direction : undefined,
        page: 1,
      }),
      replace: true,
    })

  return (
    <>
      <OnsiteFormReportModal
        form={reportForm}
        workspaceId={workspaceId}
        onClose={() => setReportForm(null)}
      />
      <PagedTable
        onPageChange={(next) => void navigate({ search: withPage(next) })}
        options={getSiteOnsiteFormsListQueryOptions(workspaceId, onsiteFormsListParams(search))}
        search={search}
        loadErrorTitle={t(($) => $.onsiteForms.loadError)}
        collection={t(($) => $.nav.onsite)}
        pageHeader={{
          description: 'onsiteForms',
          add: (
            <AddButtonLink
              label={t(($) => $.onsiteForms.add)}
              to={newRoute.to}
              params={{ workspaceId }}
              search
            />
          ),
          search: <DataGrid.GlobalFilter placeholder={t(($) => $.table.searchName)} />,
          toolbar: (
            <>
              <DataGrid.SelectFilter
                column="purpose"
                data={zSiteOnsiteFormPurpose.options.map((value) => ({
                  value,
                  label:
                    value === 'notice'
                      ? t(($) => $.onsiteForms.kindBanner)
                      : t(($) => $.onsiteForms.kindForm),
                }))}
              />
              <DataGrid.ToggleFilter column="archived" />
            </>
          ),
        }}
        sort={{
          column: search.sort,
          direction: search.direction ?? SortDirection.desc,
          onChange: (_column, direction) => changeSort(direction),
          onClear: () => changeSort(undefined),
        }}
        empty={{
          title: t(($) => $.onsiteForms.none),
          action: (
            <EmptyAddLink
              label={t(($) => $.onsiteForms.add)}
              to={newRoute.to}
              params={{ workspaceId }}
              search
            />
          ),
        }}
        columnVisibility={{ archived: false }}
        rowClick={{ link: detail }}
        columns={[
          {
            accessorKey: 'name',
            header: t(($) => $.onsiteForms.name),
            cell: ({ row: { original: form } }) => (
              <RowLink link={detail(form)}>{form.name}</RowLink>
            ),
          },
          {
            accessorKey: 'purpose',
            header: t(($) => $.onsiteForms.purpose),
            filterFn: selectFilterFn,
            cell: ({ row: { original: form } }) => <FormPurpose purpose={form.purpose} />,
          },
          {
            accessorKey: 'format',
            header: t(($) => $.onsiteForms.format),
            cell: ({ row: { original: form } }) => <FormFormat format={form.format} />,
          },
          {
            accessorKey: 'activityState',
            header: t(($) => $.onsiteForms.status),
            cell: ({ row: { original: form } }) => <FormStatus form={form} />,
          },
          {
            accessorKey: SiteOnsiteFormsSort.priority,
            header: t(($) => $.onsiteForms.onsitePriority),
            enableSorting: true,
            sortDescFirst: true,
            cell: ({ row: { original: form } }) => <FormPriority priority={form.priority} />,
          },
          {
            accessorKey: 'views',
            header: t(($) => $.onsiteForms.listViews),
            cell: ({ row: { original: form } }) => formatNumber(form.views),
          },
          {
            accessorKey: 'submitRate',
            header: t(($) => $.onsiteForms.listSubmitRate),
            cell: ({ row: { original: form } }) => {
              // A banner takes no submit.
              if (form.purpose === 'notice') {
                return '-'
              }
              return form.submitRate === null
                ? t(($) => $.onsiteForms.submitRateUnavailable)
                : formatPercent(form.submitRate)
            },
          },
          {
            accessorKey: 'newContacts',
            header: t(($) => $.onsiteForms.listNewContacts),
            cell: ({ row: { original: form } }) =>
              form.purpose === 'notice' ? '-' : formatNumber(form.newContacts),
          },
          {
            id: 'archived',
            accessorFn: (form) => Boolean(form.archivedAt),
            header: t(($) => $.archive.archived),
            filterFn: 'equals',
          },
          {
            id: 'actions',
            header: t(($) => $.table.actions),
            meta: { type: 'actions' },
            cell: ({ row: { original: form } }) => (
              <RowActionsMenu>
                <Menu.Item
                  leftSection={<Icon icon={IconChartBar} />}
                  onClick={() => setReportForm(form)}
                >
                  {t(($) => $.onsiteForms.viewReport)}
                </Menu.Item>
                <FormLifecycleActions form={form} workspaceId={workspaceId} />
              </RowActionsMenu>
            ),
          },
        ]}
      />
      <Outlet />
    </>
  )
}
