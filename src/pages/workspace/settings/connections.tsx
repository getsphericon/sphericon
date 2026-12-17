import {
  Alert,
  Box,
  Button,
  EmptyState,
  Group,
  List,
  Loader,
  Menu,
  Modal,
  Stack,
  Text,
} from '@mantine/core'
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
import { useSelector } from '@tanstack/react-form'
import { useMutation, useQuery, useSuspenseQuery } from '@tanstack/react-query'
import { Activity, useState } from 'react'
import { useTranslation } from 'react-i18next'

import { DataTable } from '../../../components/DataTable.tsx'
import { headerControl } from '../../../components/headerControl.ts'
import { LeaveDialog } from '../../../components/LeaveDialog.tsx'
import { QueryBoundary } from '../../../components/QueryBoundary.tsx'
import { RelativeTime } from '../../../components/RelativeTime.tsx'
import { RowActionsMenu } from '../../../components/RowActionsMenu.tsx'
import { RowButton } from '../../../components/RowLink.tsx'
import { TableSkeleton } from '../../../components/Skeletons.tsx'
import { AutocompleteField, PasswordField, SelectField, TextField } from '../../../forms/fields.tsx'
import { refusedBy } from '../../../forms/refusals.ts'
import type { Refused } from '../../../forms/refusals.ts'
import { SaveForm } from '../../../forms/SaveForm.tsx'
import { useAppForm } from '../../../forms/useAppForm.ts'
import {
  siteConnectionsCatalogOptions,
  siteConnectionsCheckMutation,
  siteConnectionsCreateMutation,
  siteConnectionsDeleteMutation,
  siteConnectionsDependenciesOptions,
  siteConnectionsSetOrderSubscriptionMutation,
  siteConnectionsSetPauseMutation,
  siteConnectionsListOptions,
  siteConnectionsUpdateMutation,
  siteConnectionsStartOAuthMutation,
  siteConnectionsRevokeOAuthMutation,
} from '../../../generated/site/@tanstack/react-query.gen.ts'
import type {
  ConnectionCheck,
  ConnectionResource,
  CreateConnectionInput,
  SiteProviderCatalogEntry,
} from '../../../generated/site/types.gen.ts'
import {
  zCreateConnectionInput,
  zSiteStartConnectionOAuthInput,
} from '../../../generated/site/zod.gen.ts'
import { useConfirmation } from '../../../hooks/useConfirmation.tsx'
import { useDeleteResource } from '../../../hooks/useDeleteResource.ts'
import { useResourceMutation } from '../../../hooks/useResourceMutation.ts'
import { Route } from '../../../routes/workspaces/$workspaceId/settings/connections.tsx'
import { can } from '../../../utils/permissions.ts'
import {
  readSetup,
  setupChoice,
  setupChoices,
  setupText,
  usesConnectionSettings,
  validSetupValue,
} from '../providerSetup.ts'
import type { SetupField } from '../providerSetup.ts'
import { SetupGuideLink } from '../SetupGuideLink.tsx'
import { CustomerImport } from './CustomerImport.tsx'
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

  const [reviewing, setReviewing] = useState<ConnectionResource>()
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
  const confirm = useConfirmation()
  const revoke = useResourceMutation({
    mutation: siteConnectionsRevokeOAuthMutation(),
    successMessage: t(($) => $.settings.connectionOAuth.revoked),
    errorTitle: t(($) => $.settings.connectionOAuth.error),
  })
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
  const pause = useResourceMutation({
    mutation: siteConnectionsSetPauseMutation(),
    errorTitle: t(($) => $.settings.connections.pauseError),
  })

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
                        disabled={revoke.isPending}
                        onClick={() =>
                          confirm({
                            title: t(($) => $.settings.connectionOAuth.revoke),
                            description: t(($) => $.settings.connectionOAuth.revokeDescription),
                            confirmLabel: t(($) => $.settings.connectionOAuth.revoke),
                            onConfirm: () =>
                              revoke.mutate({ path: { workspaceId, id: record.id } }),
                          })
                        }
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
                    onClick={() => setReviewing(record)}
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
                      disabled={pause.isPending}
                      leftSection={
                        record.paused ? <IconPlayerPlay size={16} /> : <IconPlayerPause size={16} />
                      }
                      onClick={() =>
                        pause.mutate({
                          path: { workspaceId, id: record.id },
                          body: { paused: !record.paused },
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
          connection={reviewing}
          canManage={canManage}
          onClose={() => setReviewing(undefined)}
        />
      )}
    </>
  )
}

export function ConnectionCheckModal({
  record,
  report,
  pending,
  failed,
  onClose,
  onRetry,
  onEdit,
  onReauthorize,
}: {
  record: ConnectionResource
  report: ConnectionCheck | undefined
  pending: boolean
  failed: boolean
  onClose: () => void
  onRetry: () => void
  onEdit: ((record: ConnectionResource) => void) | undefined
  onReauthorize?: () => void
}) {
  const { t } = useTranslation()
  return (
    <Modal opened onClose={onClose} title={t(($) => $.settings.connections.test)}>
      <Stack>
        <Text fw={500}>{record.name}</Text>
        {pending && <Loader aria-label={t(($) => $.settings.connections.checking)} />}
        {failed && (
          <Alert color="red" role="alert">
            {t(($) => $.settings.connections.checkError)}
          </Alert>
        )}
        {report && <ConnectionCheckReport report={report} />}
        {record.providerId === 'shopify' && report?.issue === 'permissionDenied' && (
          <Text size="sm">{t(($) => $.settings.connectionOAuth.fixedScopes)}</Text>
        )}
        {!pending && (
          <Group justify="end">
            <Button variant="default" onClick={onRetry}>
              {t(($) => $.settings.connections.testAgain)}
            </Button>
            {onEdit && record.canChangeAuthorization && report?.issue === 'invalidCredentials' && (
              <Button
                onClick={() => {
                  onClose()
                  if (record.providerId === 'shopify') {
                    onReauthorize?.()
                  } else {
                    onEdit(record)
                  }
                }}
              >
                {record.providerId === 'shopify'
                  ? t(($) => $.settings.connectionOAuth.reauthorize)
                  : t(($) => $.settings.connections.replaceCredentials)}
              </Button>
            )}
          </Group>
        )}
      </Stack>
    </Modal>
  )
}

function ConnectionCheckReport({ report }: { report: ConnectionCheck }) {
  const { t, i18n } = useTranslation()
  const states: Record<string, string> = {
    available: t(($) => $.settings.connectionCheck.available),
    unavailable: t(($) => $.settings.connectionCheck.unavailable),
    unknown: t(($) => $.settings.connectionCheck.unknown),
  }
  const state = (value: string) => states[value] ?? states.unknown
  const issues: Record<string, string> = {
    invalidCredentials: t(($) => $.settings.connectionCheck.invalidCredentials),
    permissionDenied: t(($) => $.settings.connectionCheck.permissionDenied),
    setupRequired: t(($) => $.settings.connectionCheck.setupRequired),
    temporarilyUnavailable: t(($) => $.settings.connections.checkError),
    unsupported: t(($) => $.settings.connectionCheck.unsupported),
  }
  const capabilities: Record<string, string> = {
    smsSend: t(($) => $.settings.providerCatalog.smsSend),
    telegramBot: t(($) => $.settings.integrations.providers.telegram),
    emailSend: t(($) => $.settings.providerCatalog.emailSend),
    deliveryCallbacks: t(($) => $.settings.providerCatalog.deliveryCallbacks),
  }
  const hooks: Record<string, string> = {
    configured: t(($) => $.settings.connectionCheck.hookConfigured),
    setupRequired: t(($) => $.settings.connectionCheck.hookSetupRequired),
    verified: t(($) => $.settings.connectionCheck.hookVerified),
  }
  const balance =
    report.accountBalance &&
    new Intl.NumberFormat(i18n.resolvedLanguage, {
      style: 'currency',
      currency: report.accountBalance.currency,
    }).format(report.accountBalance.amount)

  return (
    <Stack gap="sm" aria-live="polite">
      <Group justify="space-between">
        <Text>{t(($) => $.settings.connectionCheck.access)}</Text>
        <Text fw={500}>{state(report.access)}</Text>
      </Group>
      {issues[report.issue] && <Alert color="yellow">{issues[report.issue]}</Alert>}
      {report.permissions.map((permission) => (
        <Group key={permission.permission} justify="space-between">
          <Text>
            {permission.permission === 'accountBalanceRead'
              ? t(($) => $.settings.connectionCheck.balancePermission)
              : permission.permission}
          </Text>
          <Text fw={500}>{state(permission.availability)}</Text>
        </Group>
      ))}
      {balance && (
        <Group justify="space-between">
          <Text>{t(($) => $.settings.connectionCheck.balance)}</Text>
          <Text fw={500}>{balance}</Text>
        </Group>
      )}
      {report.features.map(
        (feature) =>
          capabilities[feature.capability] && (
            <Stack key={feature.capability} gap={4}>
              <Group justify="space-between">
                <Text>{capabilities[feature.capability]}</Text>
                <Text fw={500}>{state(feature.availability)}</Text>
              </Group>
              {hooks[feature.hookState] && <Text size="sm">{hooks[feature.hookState]}</Text>}
              {issues[feature.issue] && <Text size="sm">{issues[feature.issue]}</Text>}
            </Stack>
          ),
      )}
    </Stack>
  )
}

export function ConnectionUsesDialog({
  workspaceId,
  connection,
  canManage,
  onClose,
}: {
  workspaceId: string
  connection: ConnectionResource
  canManage: boolean
  onClose: () => void
}) {
  const { t } = useTranslation()
  const remove = useDeleteResource({
    mutation: siteConnectionsDeleteMutation(),
    workspaceId,
    errorTitle: t(($) => $.settings.connections.deleteError),
    consequence: t(($) => $.settings.connections.deleteDescription),
    onDone: onClose,
  })
  return (
    <Modal opened onClose={onClose} title={t(($) => $.settings.connections.reviewUses)}>
      <QueryBoundary errorTitle={t(($) => $.settings.connections.usesError)} fallback={<Loader />}>
        <ConnectionUses
          workspaceId={workspaceId}
          connection={connection}
          onRemove={canManage && connection.canDelete ? () => remove(connection.id) : undefined}
        />
      </QueryBoundary>
    </Modal>
  )
}

function ConnectionUses({
  workspaceId,
  connection,
  onRemove,
}: {
  workspaceId: string
  connection: ConnectionResource
  onRemove: (() => void) | undefined
}) {
  const { t } = useTranslation()
  const { data } = useSuspenseQuery(
    siteConnectionsDependenciesOptions({ path: { workspaceId, id: connection.id } }),
  )

  return (
    <Stack>
      <Text fw={500}>{connection.name}</Text>
      {connection.lastOrderConflictAt && (
        <Alert title={t(($) => $.settings.connections.lastOrderConflict)}>
          <RelativeTime value={connection.lastOrderConflictAt} />
        </Alert>
      )}
      {data.senders.length > 0 || data.orderSubscription ? (
        <>
          <Text>{t(($) => $.settings.connections.removeUsesFirst)}</Text>
          <List>
            {data.orderSubscription && (
              <List.Item>{t(($) => $.settings.connections.stopLiveOrders)}</List.Item>
            )}
            {data.senders.map((sender) => (
              <List.Item key={sender.id}>{sender.name}</List.Item>
            ))}
          </List>
        </>
      ) : (
        <>
          <Text>{t(($) => $.settings.connections.unused)}</Text>
          {onRemove && (
            <Button onClick={onRemove}>{t(($) => $.settings.connections.remove)}</Button>
          )}
        </>
      )}
    </Stack>
  )
}

export function EditConnectionForm({
  workspaceId,
  record,
  onDone,
}: {
  workspaceId: string
  record: ConnectionResource
  onDone: () => void
}) {
  const catalog = useQuery(siteConnectionsCatalogOptions({ path: { workspaceId } }))
  const entry = catalog.data?.find((provider) => provider.providerId === record.providerId)
  return (
    <ConnectionForm
      workspaceId={workspaceId}
      record={record}
      accountSchema={
        record.canChangeAuthorization && entry && usesConnectionSettings(entry.setup)
          ? entry.accountSchema
          : undefined
      }
      onDone={onDone}
    />
  )
}

function ConnectionForm({
  workspaceId,
  accountSchema,
  providerId,
  record,
  onBack,
  onDone,
}: {
  onBack?: () => void
  workspaceId: string
  accountSchema: string | undefined
  providerId?: string
  record?: ConnectionResource
  onDone: () => void
}) {
  const { i18n, t } = useTranslation()
  const [reviewing, setReviewing] = useState(false)
  const schema = readSetup(accountSchema)
  const language = i18n.resolvedLanguage ?? i18n.language
  const fields = Object.entries(schema?.properties ?? {})
  const defaultValues: CreateConnectionInput = {
    name: record?.name ?? '',
    authorization: record ? {} : setupDefaults(fields),
  }
  const form = useAppForm({
    defaultValues,
    validators: {
      onDynamic: zCreateConnectionInput.superRefine((value, ctx) => {
        for (const [name, field] of fields) {
          const required = !record && (schema?.required.includes(name) ?? false)
          if (!validSetupValue(field, value.authorization[name] ?? '', required)) {
            ctx.addIssue({
              code: 'custom',
              path: ['authorization', name],
              message: t(($) => $.settings.connections.invalidSetting),
            })
          }
        }
      }),
      onSubmitAsync: async ({ value, formApi }): Promise<Refused> => {
        if (!reviewing) {
          setReviewing(true)
          return undefined
        }
        const refusal = await refusedBy(formApi, save(value))
        if (refusal) {
          setReviewing(false)
        }
        return refusal
      },
    },
  })
  const create = useResourceMutation({
    mutation: siteConnectionsCreateMutation(),
    errorTitle: t(($) => $.settings.connections.createError),
    form,
    onDone,
  })
  const update = useResourceMutation({
    mutation: siteConnectionsUpdateMutation(),
    errorTitle: t(($) => $.settings.connections.updateError),
    form,
    onDone,
  })
  const pending = create.isPending || update.isPending
  const changed = useSelector(form.store, (state) => !state.isDefaultValue)
  const saveLabel = t(($) => $.settings.connections[record ? 'save' : 'add'])
  async function save(body: CreateConnectionInput) {
    const authorization = Object.fromEntries(
      Object.entries(body.authorization).filter(([, value]) => value !== ''),
    )
    const settings = { ...body, authorization }
    if (record) {
      await update.mutateAsync({ path: { workspaceId, id: record.id }, body: settings })
    } else {
      await create.mutateAsync({
        path: { workspaceId },
        body: { ...settings, ...(providerId ? { providerId } : {}) },
      })
    }
  }
  if (!record && !schema) {
    return <Alert>{t(($) => $.settings.providerCatalog.upgradeRequired)}</Alert>
  }

  return (
    <>
      <SaveForm form={form} pending={pending}>
        <Stack>
          {reviewing && (
            <form.Subscribe selector={(state) => state.values}>
              {(values) => <ConnectionReview values={values} fields={fields} language={language} />}
            </form.Subscribe>
          )}
          <Box hidden={reviewing}>
            <Stack>
              <ConnectionIntro
                workspaceId={workspaceId}
                providerId={providerId ?? record?.providerId}
                schema={schema}
                language={language}
              />
              <form.AppField name="name">
                {(field) => (
                  <field.TextField
                    label={t(($) => $.settings.connections.name)}
                    required
                    data-autofocus
                  />
                )}
              </form.AppField>
              {record && fields.length > 0 && (
                <Text size="sm" c="dimmed">
                  {t(($) => $.settings.connections.rotationHelp)}
                </Text>
              )}
              {fields.map(([name, definition]) => {
                const text = setupText(definition, language)
                const props = {
                  label: text.title ?? name,
                  description:
                    record && definition.writeOnly
                      ? [text.description, t(($) => $.settings.integrations.fields.secretKeep)]
                          .filter(Boolean)
                          .join(' ')
                      : text.description,
                  withAsterisk: !record && (schema?.required.includes(name) ?? false),
                }
                return (
                  <form.AppField key={name} name={`authorization.${name}`}>
                    {() => <AccountFieldInput definition={definition} {...props} />}
                  </form.AppField>
                )
              })}
            </Stack>
          </Box>
          <Group justify="end">
            {(reviewing || onBack) && (
              <Button
                type="button"
                variant="default"
                disabled={pending}
                onClick={reviewing ? () => setReviewing(false) : onBack}
              >
                {t(($) => $.settings.connections.back)}
              </Button>
            )}
            <Button type="submit" loading={pending}>
              {reviewing ? saveLabel : t(($) => $.settings.connections.review)}
            </Button>
          </Group>
        </Stack>
      </SaveForm>
      <LeaveDialog dirty={changed && !pending} message={t(($) => $.leave.message)} />
    </>
  )
}

// A new account starts from the values its manifest suggests.
function setupDefaults(fields: [string, SetupField][]): Record<string, string> {
  return Object.fromEntries(
    fields.flatMap(([name, field]) => (field.default ? [[name, field.default]] : [])),
  )
}

// The input of an account field, by what its manifest says the field takes.
function AccountFieldInput({
  definition,
  ...props
}: {
  definition: SetupField
  label: string
  description: string | undefined
  withAsterisk: boolean
}) {
  if (definition.writeOnly) {
    return <PasswordField {...props} />
  }
  if (definition.enum?.length) {
    return <SelectField {...props} data={setupChoices(definition)} allowDeselect={false} />
  }
  if (definition.examples?.length) {
    return (
      <AutocompleteField
        {...props}
        clearable
        data={definition.examples}
        // Mantine matches the value the field holds, and people look a region up by its name.
        filter={({ options, search }) =>
          options.filter(
            (option) =>
              'value' in option &&
              `${option.value} ${setupChoice(definition, option.value)}`
                .toLowerCase()
                .includes(search.trim().toLowerCase()),
          )
        }
        renderOption={({ option }) => (
          <div>
            <Text size="sm">{setupChoice(definition, option.value)}</Text>
            <Text size="xs" c="dimmed">
              {option.value}
            </Text>
          </div>
        )}
      />
    )
  }
  return <TextField {...props} />
}

function ConnectionIntro({
  workspaceId,
  providerId,
  schema,
  language,
}: {
  workspaceId: string
  providerId: string | undefined
  schema: ReturnType<typeof readSetup>
  language: string
}) {
  const intro = schema ? setupText(schema, language) : undefined
  return (
    <>
      {intro?.title && <Text fw={500}>{intro.title}</Text>}
      {intro?.description && (
        <Text size="sm" c="dimmed">
          {intro.description}
        </Text>
      )}
      {schema && providerId && <SetupGuideLink workspaceId={workspaceId} providerId={providerId} />}
    </>
  )
}

function ConnectionReview({
  values,
  fields,
  language,
}: {
  values: CreateConnectionInput
  fields: [string, SetupField][]
  language: string
}) {
  const { t } = useTranslation()
  return (
    <Stack gap="xs">
      <Text fw={500}>{values.name}</Text>
      {fields.map(([name, field]) => {
        const value = values.authorization[name]
        if (!value) {
          return null
        }
        return (
          <Group key={name} justify="space-between">
            <Text>{setupText(field, language).title ?? name}</Text>
            <Text>
              {field.writeOnly
                ? t(($) => $.settings.connections.hiddenSetting)
                : setupChoice(field, value)}
            </Text>
          </Group>
        )
      })}
    </Stack>
  )
}

function OAuthConnectionForm({
  onBack,
  workspaceId,
  providerId,
  accountSchema,
}: {
  onBack: () => void
  workspaceId: string
  providerId: string
  accountSchema: string
}) {
  const { i18n, t } = useTranslation()
  const shop = readSetup(accountSchema)?.properties.shop
  const form = useAppForm({
    defaultValues: { name: '', account: '', providerId },
    validators: {
      onDynamic: zSiteStartConnectionOAuthInput,
      onSubmitAsync: async ({ value, formApi }): Promise<Refused> =>
        refusedBy(formApi, submit(value)),
    },
  })
  const start = useResourceMutation({
    mutation: siteConnectionsStartOAuthMutation(),
    errorTitle: t(($) => $.settings.connectionOAuth.error),
    form,
    onDone: (redirect) => window.location.assign(redirect.authorizationUrl),
  })
  async function submit(body: { name: string; account: string; providerId: string }) {
    await start.mutateAsync({ path: { workspaceId }, body })
  }
  const changed = useSelector(form.store, (state) => !state.isDefaultValue)
  return (
    <>
      <SaveForm form={form} pending={start.isPending}>
        <Stack>
          <SetupGuideLink workspaceId={workspaceId} providerId={providerId} />
          <form.AppField name="name">
            {(field) => (
              <field.TextField
                data-autofocus
                required
                label={t(($) => $.settings.connections.name)}
              />
            )}
          </form.AppField>
          <form.AppField name="account">
            {(field) => (
              <field.TextField
                required
                label={t(($) => $.settings.connectionOAuth.account)}
                description={
                  shop && setupText(shop, i18n.resolvedLanguage ?? i18n.language).description
                }
                placeholder="example.myshopify.com"
              />
            )}
          </form.AppField>
          <Group justify="end">
            <Button type="button" variant="default" disabled={start.isPending} onClick={onBack}>
              {t(($) => $.settings.connections.back)}
            </Button>
            <Button type="submit" loading={start.isPending}>
              {t(($) => $.settings.connectionOAuth.authorize)}
            </Button>
          </Group>
        </Stack>
      </SaveForm>
      <LeaveDialog dirty={changed && !start.isPending} message={t(($) => $.leave.message)} />
    </>
  )
}
