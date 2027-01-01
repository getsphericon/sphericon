import { Menu } from '@mantine/core'
import { IconArrowBackUp } from '@tabler/icons-react'
import { useSuspenseQuery } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'

import { Icon } from '../../../components/Icon.tsx'
import { PagedTable } from '../../../components/PagedTable.tsx'
import { AnchorLink } from '../../../components/RouterLink.tsx'
import { RowActionsMenu } from '../../../components/RowActionsMenu.tsx'
import type { SiteAdSpendLoadResource } from '../../../generated/site-orval/models.ts'
import {
  getSiteAdSpendLoadsListQueryOptions,
  useSiteAdSpendLoadsUndo,
} from '../../../generated/site-orval/site-ad-spend/site-ad-spend.ts'
import { useConfirmation } from '../../../hooks/useConfirmation.tsx'
import { useFormat } from '../../../hooks/useFormat.ts'
import { useMutationFeedback } from '../../../hooks/useMutationFeedback.ts'
import { Route as adSpendRoute } from '../../../routes/workspaces/$workspaceId/analytics/ad-spend.tsx'
import { Route as importsRoute } from '../../../routes/workspaces/$workspaceId/analytics/ad-spend_/imports.tsx'
import { withPage } from '../../../searchSchemas.ts'
import { can } from '../../../utils/permissions.ts'
import { workspaceOptions } from '../../../utils/workspace.ts'

// The files of ad spend that were loaded, the latest first, each undone at once (ADR 0427). One whose
// rows all went to later files, or were deleted, has nothing to undo and stays as a record.
export function AdSpendImportsPage() {
  const { t } = useTranslation()
  const { workspaceId } = importsRoute.useParams()
  const { data: workspace } = useSuspenseQuery(workspaceOptions(workspaceId))
  const manage = can(workspace, 'ad_spend:manage')
  const search = importsRoute.useSearch()
  const navigate = importsRoute.useNavigate()
  const { formatDateTime, formatNumber, formatZonedDateTime } = useFormat()
  const feedback = useMutationFeedback()
  const confirm = useConfirmation()
  const undo = useSiteAdSpendLoadsUndo({
    mutation: {
      onSuccess: (_, { data }) =>
        feedback.success(t(($) => $.adSpend.selection.deleted, { count: data.confirmedRows })),
      onError: (error) =>
        feedback.error(
          error,
          t(($) => $.adSpend.imports.undoError),
        ),
    },
  })
  const loadedBy = (load: SiteAdSpendLoadResource) =>
    load.loadedBy ?? t(($) => $.adSpend.imports.formerMember)
  const confirmUndo = (load: SiteAdSpendLoadResource) =>
    confirm({
      title: t(($) => $.adSpend.imports.undo),
      name: t(($) => $.adSpend.imports.name, {
        time: formatZonedDateTime(load.createdAt),
        member: loadedBy(load),
      }),
      description: [
        t(($) => $.adSpend.imports.undoConsequence, { count: load.rowsLeft }),
        ...(load.replacedRows > 0
          ? [t(($) => $.adSpend.imports.undoReplaced, { count: load.replacedRows })]
          : []),
      ].join(' '),
      confirmLabel: t(($) => $.adSpend.imports.undo),
      onConfirm: () =>
        undo.mutate({
          workspaceId,
          adSpendLoadId: load.id,
          data: { confirmedRows: load.rowsLeft },
        }),
    })

  return (
    <PagedTable
      onPageChange={(next) => void navigate({ search: withPage(next) })}
      options={getSiteAdSpendLoadsListQueryOptions(workspaceId, { page: search.page })}
      loadErrorTitle={t(($) => $.adSpend.imports.loadError)}
      collection={t(($) => $.adSpend.imports.title)}
      pageHeader={{
        trail: (
          <AnchorLink to={adSpendRoute.to} params={{ workspaceId }}>
            {t(($) => $.adSpend.title)}
          </AnchorLink>
        ),
      }}
      empty={{
        title: t(($) => $.adSpend.imports.noRecords),
        description: t(($) => $.adSpend.imports.emptyState),
      }}
      rowClick="none"
      columns={[
        {
          accessorKey: 'createdAt',
          header: t(($) => $.adSpend.imports.importedAt),
          cell: ({ row: { original: load } }) => formatDateTime(load.createdAt),
        },
        {
          accessorKey: 'loadedBy',
          header: t(($) => $.adSpend.imports.importedBy),
          cell: ({ row: { original: load } }) => loadedBy(load),
        },
        {
          accessorKey: 'rowCount',
          header: t(($) => $.adSpend.imports.rowCount),
          meta: { align: 'end' },
          cell: ({ row: { original: load } }) => formatNumber(load.rowCount),
        },
        {
          accessorKey: 'rowsLeft',
          header: t(($) => $.adSpend.imports.rowsLeft),
          meta: { align: 'end' },
          cell: ({ row: { original: load } }) => formatNumber(load.rowsLeft),
        },
        {
          id: 'actions',
          header: t(($) => $.table.actions),
          meta: { type: 'actions' },
          cell: ({ row: { original: load } }) =>
            manage && load.rowsLeft > 0 ? (
              <RowActionsMenu>
                <Menu.Item
                  leftSection={<Icon icon={IconArrowBackUp} />}
                  onClick={() => confirmUndo(load)}
                >
                  {t(($) => $.adSpend.imports.undo)}
                </Menu.Item>
              </RowActionsMenu>
            ) : null,
        },
      ]}
    />
  )
}
