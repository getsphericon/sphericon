import { Button, EmptyState, Menu, Modal } from '@mantine/core'
import { useDisclosure } from '@mantine/hooks'
import {
  IconDownload,
  IconEye,
  IconHistory,
  IconPencil,
  IconLayoutGrid,
  IconPlayerPause,
  IconPlayerPlay,
  IconPlug,
  IconPlugOff,
  IconRefresh,
  IconUsers,
} from '@tabler/icons-react'
import { useMutation, useSuspenseQuery } from '@tanstack/react-query'
import { Activity, useState } from 'react'
import { useTranslation } from 'react-i18next'

import { DataTable } from '../../../components/DataTable.tsx'
import { headerControl } from '../../../components/headerControl.ts'
import { QueryBoundary } from '../../../components/QueryBoundary.tsx'
import { RowActionsMenu } from '../../../components/RowActionsMenu.tsx'
import { RowButton } from '../../../components/RowLink.tsx'
import { ConnectionForm } from '../../../components/sending-setup/ConnectionForm.tsx'
import { usesConnectionSettings } from '../../../components/sending-setup/providerSetup.ts'
import { TableSkeleton } from '../../../components/Skeletons.tsx'
import {
  siteConnectionsCheckMutation,
  siteConnectionsSetOrderSubscriptionMutation,
  siteConnectionsListOptions,
  siteConnectionsStartOAuthMutation,
} from '../../../generated/site/@tanstack/react-query.gen.ts'
import type {
  ConnectionResource,
  SiteProviderCatalogEntry,
} from '../../../generated/site/types.gen.ts'
import { useResourceMutation } from '../../../hooks/useResourceMutation.ts'
import { Route } from '../../../routes/workspaces/$workspaceId/settings/connections.tsx'
import { can } from '../../../utils/permissions.ts'
import { ConnectionCheckModal, EditConnectionForm } from './ConnectionForms.tsx'
import { ConnectionUsesDialog } from './ConnectionUsesDialog.tsx'
import type { ConnectionUseAction } from './ConnectionUsesDialog.tsx'
import { CustomerImport } from './CustomerImport.tsx'
import { OAuthConnectionForm } from './OAuthConnectionForm.tsx'
import { OrderImport } from './OrderImport.tsx'
import { ProviderCatalog } from './ProviderCatalog.tsx'
import { SettingsFrame } from './SettingsFrame.tsx'
import { StoreOrderEvents } from './StoreOrderEvents.tsx'

const providerNames: Record<string, string> = { vonage: 'Vonage', shopify: 'Shopify' }

export function ConnectionsPage() {
  const { workspaceId } = Route.useParams()
  const { t } = useTranslation()
  const [opened, { open, close }] = useDisclosure()
  const [connecting, setConnecting] = useState<SiteProviderCatalogEntry>()
  const [editing, setEditing] = useState<ConnectionResource>()
  function openCatalog() {
    setConnecting(undefined)
    open()
  }

  return (
    <SettingsFrame
      workspaceId={workspaceId}
      title={t(($) => $.settings.connections.title)}
      renderAdd={() => (
        <Button
          {...headerControl}
          leftSection={<IconLayoutGrid size={14} aria-hidden />}
          onClick={openCatalog}
        >
          {t(($) => $.settings.providerCatalog.title)}
        </Button>
      )}
    >
      {(workspace) => (
        <>
          <QueryBoundary
            errorTitle={t(($) => $.settings.connections.loadError)}
            fallback={<TableSkeleton />}
          >
            <ConnectionsTable
              workspaceId={workspaceId}
              onAdd={openCatalog}
              canImportCustomers={can(workspace, 'contacts:import')}
              onEdit={can(workspace, 'integrations:manage') ? setEditing : undefined}
            />
          </QueryBoundary>
          <Modal
            opened={opened}
            onClose={close}
            size={connecting ? 'md' : 'xl'}
            title={connecting?.displayName ?? t(($) => $.settings.providerCatalog.title)}
          >
            {opened && connecting?.setup === 'oauth' && (
              <OAuthConnectionForm
                onBack={openCatalog}
                workspaceId={workspaceId}
                providerId={connecting.providerId}
                accountSchema={connecting.accountSchema}
              />
            )}
            {opened && connecting && usesConnectionSettings(connecting.setup) && (
              <ConnectionForm
                workspaceId={workspaceId}
                onBack={openCatalog}
                accountSchema={connecting.accountSchema}
                providerId={connecting.providerId}
                onDone={close}
              />
            )}
            {opened && (
              <Activity mode={connecting ? 'hidden' : 'visible'}>
                <ProviderCatalog
                  workspaceId={workspaceId}
                  canManage={can(workspace, 'integrations:manage')}
                  onConnect={setConnecting}
                />
              </Activity>
            )}
          </Modal>
          <Modal
            opened={Boolean(editing)}
            onClose={() => setEditing(undefined)}
            title={t(($) => $.settings.connections.edit)}
          >
            {editing && (
              <EditConnectionForm
                workspaceId={workspaceId}
                record={editing}
                onDone={() => setEditing(undefined)}
              />
            )}
          </Modal>
        </>
      )}
    </SettingsFrame>
  )
}

function canStartLiveOrders(record: ConnectionResource) {
  return record.orderSubscriptionState !== 'active' && !record.paused
}

function ConnectionsTable({
  workspaceId,
  canImportCustomers,
  onAdd,
  onEdit,
}: {
  workspaceId: string
  canImportCustomers: boolean
  onAdd: () => void
  onEdit: ((record: ConnectionResource) => void) | undefined
}) {
  const canManage = onEdit !== undefined
  const { t } = useTranslation()
  const options = siteConnectionsListOptions({ path: { workspaceId } })
  const { data } = useSuspenseQuery(options)

  const [reviewing, setReviewing] = useState<{
    connection: ConnectionResource
    action: ConnectionUseAction
  }>()
  const [checking, setChecking] = useState<ConnectionResource>()
  const [importingOrders, setImportingOrders] = useState<ConnectionResource>()
  const [orderEventConnectionID, setOrderEventConnectionID] = useState('')
  const [importing, setImporting] = useState<ConnectionResource>()
  const check = useMutation(siteConnectionsCheckMutation())
  const runCheck = (record: ConnectionResource) =>
    check.mutate({ path: { workspaceId, id: record.id } })
  const closeCheck = () => {
    setChecking(undefined)
    check.reset()
  }
  const startOAuth = useResourceMutation({
    mutation: siteConnectionsStartOAuthMutation(),
    errorTitle: t(($) => $.settings.connectionOAuth.error),
    onDone: (redirect) => window.location.assign(redirect.authorizationUrl),
  })
  const reauthorize = (record: ConnectionResource) =>
    startOAuth.mutate({
      path: { workspaceId },
      body: { connectionId: record.id, providerId: record.providerId, name: '', account: '' },
    })
  const orderSubscription = useResourceMutation({
    mutation: siteConnectionsSetOrderSubscriptionMutation(),
    errorTitle: t(($) => $.settings.connections.liveOrdersError),
  })
  const setOrderSubscription = (record: ConnectionResource, active: boolean) =>
    orderSubscription.mutate({ path: { workspaceId, id: record.id }, body: { active } })
  return (
    <>
      {orderEventConnectionID && (
        <Modal
          opened
          onClose={() => setOrderEventConnectionID('')}
          title={t(($) => $.settings.orderEvents.title)}
        >
          <StoreOrderEvents workspaceId={workspaceId} connectionId={orderEventConnectionID} />
        </Modal>
      )}
      <Modal
        opened={Boolean(importingOrders)}
        onClose={() => setImportingOrders(undefined)}
        title={t(($) => $.settings.orderImport.title)}
      >
        {importingOrders && (
          <OrderImport
            workspaceId={workspaceId}
            connectionId={importingOrders.id}
            paused={importingOrders.paused}
          />
        )}
      </Modal>
      <Modal
        opened={Boolean(importing)}
        onClose={() => setImporting(undefined)}
        title={t(($) => $.settings.customerImport.title)}
      >
        {importing && <CustomerImport workspaceId={workspaceId} connectionId={importing.id} />}
      </Modal>
      <DataTable
        data={data}
        refreshQueryKey={options.queryKey}
        rowClick={onEdit ? { open: onEdit } : 'none'}
        columns={[
          {
            accessorKey: 'name',
            header: t(($) => $.settings.connections.name),
            cell: ({ row: { original: record } }) =>
              onEdit ? (
                <RowButton onClick={() => onEdit(record)}>{record.name}</RowButton>
              ) : (
                record.name
              ),
          },
          {
            id: 'provider',
            header: t(($) => $.settings.connections.provider),
            accessorFn: ({ providerId }) => providerNames[providerId] ?? providerId,
          },
          {
            id: 'management',
            header: t(($) => $.settings.connections.management),
            accessorFn: ({ managed }) =>
              managed
                ? t(($) => $.settings.connections.managed)
                : t(($) => $.settings.connections.workspaceManaged),
          },
          {
            id: 'status',
            header: t(($) => $.settings.connections.status),
            accessorFn: ({ paused }) =>
              paused
                ? t(($) => $.settings.connections.paused)
                : t(($) => $.settings.connections.active),
          },
          {
            id: 'actions',
            header: '',
            meta: { align: 'end' },
            cell: ({ row: { original: record } }) => {
              const canManageShopify = canManage && record.providerId === 'shopify'
              const canResumeOrders = canStartLiveOrders(record)
              return (
                <RowActionsMenu>
                  {onEdit && (
                    <Menu.Item
                      leftSection={<IconPencil size={16} />}
                      onClick={() => onEdit(record)}
                    >
                      {t(($) => $.settings.connections.edit)}
                    </Menu.Item>
                  )}
                  {canManageShopify && record.canChangeAuthorization && (
                    <>
                      <Menu.Item
                        leftSection={<IconRefresh size={16} />}
                        disabled={startOAuth.isPending}
                        onClick={() => reauthorize(record)}
                      >
                        {t(($) => $.settings.connectionOAuth.reauthorize)}
                      </Menu.Item>
                      <Menu.Item
                        leftSection={<IconPlugOff size={16} />}
                        onClick={() => setReviewing({ connection: record, action: 'revoke' })}
                      >
                        {t(($) => $.settings.connectionOAuth.revoke)}
                      </Menu.Item>
                    </>
                  )}
                  {canManageShopify && (
                    <>
                      <Menu.Item
                        leftSection={<IconDownload size={16} />}
                        onClick={() => setImportingOrders(record)}
                      >
                        {t(($) => $.settings.orderImport.title)}
                      </Menu.Item>
                      <Menu.Item
                        leftSection={<IconHistory size={16} />}
                        onClick={() => setOrderEventConnectionID(record.id)}
                      >
                        {t(($) => $.settings.orderEvents.title)}
                      </Menu.Item>
                    </>
                  )}
                  {canManageShopify && record.canSetPause && (
                    <>
                      {canResumeOrders && (
                        <Menu.Item
                          disabled={orderSubscription.isPending}
                          leftSection={<IconPlayerPlay size={16} />}
                          onClick={() => setOrderSubscription(record, true)}
                        >
                          {t(($) => $.settings.connections.startLiveOrders)}
                        </Menu.Item>
                      )}
                      {record.orderSubscriptionState !== 'inactive' && (
                        <Menu.Item
                          disabled={orderSubscription.isPending}
                          leftSection={<IconPlayerPause size={16} />}
                          onClick={() => setOrderSubscription(record, false)}
                        >
                          {t(($) => $.settings.connections.stopLiveOrders)}
                        </Menu.Item>
                      )}
                    </>
                  )}
                  {canManageShopify && canImportCustomers && (
                    <Menu.Item
                      leftSection={<IconUsers size={16} />}
                      onClick={() => setImporting(record)}
                    >
                      {t(($) => $.settings.customerImport.title)}
                    </Menu.Item>
                  )}
                  <Menu.Item
                    leftSection={<IconEye size={16} />}
                    onClick={() => setReviewing({ connection: record, action: 'review' })}
                  >
                    {t(($) => $.settings.connections.reviewUses)}
                  </Menu.Item>
                  {canManage && (
                    <Menu.Item
                      leftSection={<IconPlug size={16} />}
                      onClick={() => {
                        setChecking(record)
                        runCheck(record)
                      }}
                    >
                      {t(($) => $.settings.connections.test)}
                    </Menu.Item>
                  )}
                  {canManage && record.canSetPause && (
                    <Menu.Item
                      leftSection={
                        record.paused ? <IconPlayerPlay size={16} /> : <IconPlayerPause size={16} />
                      }
                      onClick={() =>
                        setReviewing({
                          connection: record,
                          action: record.paused ? 'resume' : 'pause',
                        })
                      }
                    >
                      {record.paused
                        ? t(($) => $.settings.connections.resume)
                        : t(($) => $.settings.connections.pause)}
                    </Menu.Item>
                  )}
                </RowActionsMenu>
              )
            },
          },
        ]}
        emptyState={
          <EmptyState title={t(($) => $.settings.connections.empty)}>
            {canManage && <Button onClick={onAdd}>{t(($) => $.settings.connections.add)}</Button>}
          </EmptyState>
        }
      />
      {checking && (
        <ConnectionCheckModal
          record={checking}
          pending={check.isPending}
          failed={check.isError}
          report={check.data}
          onClose={closeCheck}
          onRetry={() => runCheck(checking)}
          onEdit={onEdit}
          onReauthorize={() => reauthorize(checking)}
        />
      )}
      {reviewing && (
        <ConnectionUsesDialog
          workspaceId={workspaceId}
          connection={reviewing.connection}
          action={reviewing.action}
          canManage={canManage}
          onClose={() => setReviewing(undefined)}
        />
      )}
    </>
  )
}
