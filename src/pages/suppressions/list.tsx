import { Badge, Button, Menu, Radio, Stack, Text } from '@mantine/core'
import { DataGrid } from '@mantine/data-grid'
import { IconLockOpen } from '@tabler/icons-react'
import { useSelector } from '@tanstack/react-form'
import { useQuery, useSuspenseQuery } from '@tanstack/react-query'
import { Outlet } from '@tanstack/react-router'
import type { TFunction } from 'i18next'
import { useTranslation } from 'react-i18next'

import { ContactProfileLink } from '../../components/ContactProfileLink.tsx'
import { Icon } from '../../components/Icon.tsx'
import { PagedTable } from '../../components/PagedTable.tsx'
import { AddButtonLink, EmptyAddLink } from '../../components/PageHeader.tsx'
import { RoutedDialog } from '../../components/RoutedDialog.tsx'
import { RowActionsMenu } from '../../components/RowActionsMenu.tsx'
import { StatusIndicator } from '../../components/StatusIndicator.tsx'
import { refusedBy } from '../../forms/refusals.ts'
import type { Refused } from '../../forms/refusals.ts'
import { SaveForm } from '../../forms/SaveForm.tsx'
import { useAppForm } from '../../forms/useAppForm.ts'
import { SiteCreateSuppressionInput as zSiteCreateSuppressionInput } from '../../generated/site-orval/forms.ts'
import type {
  SiteCreateSuppressionInput,
  SiteSuppressionResource,
  SuppressionChannel,
  SuppressionReason,
} from '../../generated/site-orval/models.ts'
import {
  useSiteSuppressionsDelete,
  useSiteSuppressionsCreate,
  getSiteSuppressionsListQueryOptions,
} from '../../generated/site-orval/site-suppressions/site-suppressions.ts'
import { useAnalyticsChannelNames } from '../../hooks/useAnalyticsChannelNames.ts'
import { useDeleteResource } from '../../hooks/useDeleteResource.ts'
import { useMutationFeedback } from '../../hooks/useMutationFeedback.ts'
import { Route as suppressionsRoute } from '../../routes/workspaces/$workspaceId/suppressions.tsx'
import { Route as newSuppressionRoute } from '../../routes/workspaces/$workspaceId/suppressions/new.tsx'
import { withPage } from '../../searchSchemas.ts'
import { contactProfile } from '../../utils/contactProfile.ts'
import { suppressionsListParams } from '../../utils/listParams.ts'
import { can } from '../../utils/permissions.ts'
import { isErasedNumber } from '../../utils/phone.ts'
import { workspaceOptions } from '../../utils/workspace.ts'

const REASON_COLORS: Record<SuppressionReason, string> = {
  bounce: 'orange',
  soft_bounce_run: 'orange',
  complaint: 'red',
  manual: 'gray',
}

// What a destination is on each Channel, as the add form asks for it.
const destinationField: Record<
  SuppressionChannel,
  {
    label: (t: TFunction) => string
    hint: (t: TFunction) => string
    placeholder: string
    type: 'email' | 'text' | 'tel'
    canShowErasedNumber: boolean
  }
> = {
  email: {
    label: (t) => t(($) => $.suppressions.emailLabel),
    hint: (t) => t(($) => $.suppressions.emailHint),
    placeholder: 'blocked@example.com',
    type: 'email',
    canShowErasedNumber: false,
  },
  telegram: {
    label: (t) => t(($) => $.suppressions.telegramLabel),
    hint: (t) => t(($) => $.suppressions.telegramHint),
    placeholder: '123456789',
    type: 'text',
    canShowErasedNumber: false,
  },
  sms: {
    label: (t) => t(($) => $.suppressions.smsLabel),
    hint: (t) => t(($) => $.suppressions.smsHint),
    placeholder: '+14155550132',
    type: 'tel',
    canShowErasedNumber: true,
  },
  whatsapp: {
    label: (t) => t(($) => $.suppressions.smsLabel),
    hint: (t) => t(($) => $.suppressions.smsHint),
    placeholder: '+14155550132',
    type: 'tel',
    canShowErasedNumber: true,
  },
}

// A destination erased with its Contact is kept as a hash, which no one is shown.
const showsErasedNumber = ({ channel, destination }: SiteSuppressionResource) =>
  destinationField[channel].canShowErasedNumber && isErasedNumber(destination)

// SuppressionsListPage manages the workspace do-not-send list: hard bounces and
// complaints land here automatically; destinations can also be added manually.
// The send path skips every active destination listed here; a lifted one stays as a record
// and is shown on request. (Unsubscribes are a
// separate, per-source opt-out, not a suppression.) Every member reads the list; adding and
// lifting are offered only with suppressions:manage, as the API refuses everyone else.
export function SuppressionsListPage() {
  const actionFeedback = useMutationFeedback()

  const { t } = useTranslation()
  const { workspaceId } = suppressionsRoute.useParams()
  const search = suppressionsRoute.useSearch()
  const navigate = suppressionsRoute.useNavigate()
  const { data: workspace } = useQuery(workspaceOptions(workspaceId))
  const channelNames = useAnalyticsChannelNames()
  const canManage = can(workspace, 'suppressions:manage')

  const onLiftMutation = useSiteSuppressionsDelete({
    mutation: {
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.suppressions.liftError),
        ),
    },
  })
  const onLift = useDeleteResource({
    title: t(($) => $.suppressions.liftConfirmTitle),
    consequence: t(($) => $.suppressions.liftConfirmDescription),
    confirmLabel: t(($) => $.suppressions.lift),
    remove: (id) => onLiftMutation.mutate({ workspaceId, suppressionId: id }),
  })

  return (
    <Stack flex={1}>
      <PagedTable
        onPageChange={(next) => void navigate({ search: withPage(next) })}
        options={getSiteSuppressionsListQueryOptions(workspaceId, suppressionsListParams(search))}
        search={search}
        loadErrorTitle={t(($) => $.suppressions.loadError)}
        collection={t(($) => $.suppressions.title)}
        pageHeader={{
          description: 'suppressions',
          add: canManage ? (
            <AddButtonLink
              label={t(($) => $.suppressions.addSuppression)}
              to={newSuppressionRoute.to}
              params={{ workspaceId }}
              search
            />
          ) : null,
          search: <DataGrid.GlobalFilter placeholder={t(($) => $.table.searchDestination)} />,
          toolbar: <DataGrid.ToggleFilter column="lifted" />,
        }}
        empty={{
          title: t(($) => $.suppressions.empty),
          action: canManage ? (
            <EmptyAddLink
              label={t(($) => $.suppressions.addSuppression)}

              to={newSuppressionRoute.to}
              params={{ workspaceId }}
              search
            />
          ) : undefined,
        }}
        columnVisibility={{ lifted: false }}
        rowClick={{ link: (record) => contactProfile(workspaceId, record.contactId) }}
        columns={[
          {
            accessorKey: 'destination',
            header: t(($) => $.suppressions.destinationColumn),
            cell: ({ row: { original: record } }) =>
              showsErasedNumber(record) ? (
                <Text size="sm" c="dimmed" fs="italic">
                  {t(($) => $.suppressions.erasedNumber)}
                </Text>
              ) : (
                <ContactProfileLink workspaceId={workspaceId} contactId={record.contactId}>
                  {record.destination}
                </ContactProfileLink>
              ),
          },
          {
            accessorKey: 'channel',
            header: t(($) => $.suppressions.channelLabel),
            cell: ({ row: { original: record } }) => channelNames[record.channel],
          },
          {
            accessorKey: 'reason',
            header: t(($) => $.suppressions.reasonColumn),
            cell: ({ row: { original: record } }) => (
              <Badge variant="light" color={REASON_COLORS[record.reason]}>
                {t(($) => $.suppressions.reasons[record.reason])}
              </Badge>
            ),
          },
          {
            // Filters by, not shown: the grid's toggle chip lists the lifted suppressions instead
            // of the active ones (toggleFilterParam).
            id: 'lifted',
            accessorFn: (record) => Boolean(record.liftedAt),
            header: t(($) => $.suppressions.liftedBadge),
            filterFn: 'equals',
          },
          {
            id: 'actions',
            header: '',
            meta: { type: 'actions' },
            cell: ({ row: { original: record } }) => {
              if (record.liftedAt) {
                return (
                  <StatusIndicator type="stopped">
                    {t(($) => $.suppressions.liftedBadge)}
                  </StatusIndicator>
                )
              }
              if (!canManage) {
                return null
              }
              return (
                <RowActionsMenu>
                  <Menu.Item
                    leftSection={<Icon icon={IconLockOpen} />}
                    onClick={() =>
                      onLift(record.id, {
                        name: showsErasedNumber(record)
                          ? t(($) => $.suppressions.erasedNumber)
                          : record.destination,
                      })
                    }
                  >
                    {t(($) => $.suppressions.lift)}
                  </Menu.Item>
                </RowActionsMenu>
              )
            },
          },
        ]}
      />
      <Outlet />
    </Stack>
  )
}

// NewSuppressionModal is the form of a new suppression over the list, at an address of its own
// (ADR 0348).
export function NewSuppressionModal() {
  const { t } = useTranslation()
  const { workspaceId } = suppressionsRoute.useParams()
  const { data: workspace } = useSuspenseQuery(workspaceOptions(workspaceId))
  const navigate = suppressionsRoute.useNavigate()
  return (
    <RoutedDialog
      list={suppressionsRoute.to}
      title={t(($) => $.suppressions.create)}
      allowed={can(workspace, 'suppressions:manage')}
    >
      {() => (
        <SuppressionCreate
          workspaceId={workspaceId}
          // The newest is first (id desc), so the list opens at page 1 to show it. A navigation
          // of its own: useCloseDialog keeps the search as it is.
          onDone={() =>
            void navigate({
              to: suppressionsRoute.to,
              search: withPage(1),
              replace: true,
              ignoreBlocker: true,
            })
          }
        />
      )}
    </RoutedDialog>
  )
}

// The form always names its Channel, which the contract defaults to email when left out.
const suppressionCreate = zSiteCreateSuppressionInput.required({ channel: true })
type SuppressionValues = Required<SiteCreateSuppressionInput>
const blankSuppression: SuppressionValues = { channel: 'email', destination: '' }

// SuppressionCreate suppresses a destination on a Channel, sent as typed: the server trims it,
// and validates an address or normalizes a phone number (ADR 0206).
function SuppressionCreate({ workspaceId, onDone }: { workspaceId: string; onDone: () => void }) {
  const actionFeedback = useMutationFeedback()

  const { t } = useTranslation()
  const channelNames = useAnalyticsChannelNames()
  const form = useAppForm({
    defaultValues: blankSuppression,
    validators: {
      onDynamic: suppressionCreate,
      onSubmitAsync: async ({ value, formApi }): Promise<Refused> =>
        refusedBy(formApi, save(value)),
    },
  })
  const mutation = useSiteSuppressionsCreate({
    mutation: {
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.suppressions.createError),
          form,
        ),
    },
  })
  // The form's submit and the mutation each name the other: a function declaration is hoisted.
  async function save(body: SuppressionValues) {
    // Not run once the dialog is gone (docs/architecture/frontend.md, "A routed dialog").
    await mutation.mutateAsync({ workspaceId, data: body }, { onSuccess: onDone })
  }
  const channel = useSelector(form.store, (state) => state.values.channel)
  const destination = destinationField[channel]

  return (
    <SaveForm form={form} pending={mutation.isPending}>
      <Stack>
        {/* What a suppression does is the same on every Channel, so it is said once, above the
            fields: each field's hint is then a single line about its format, and the form keeps
            its height when the Channel changes. */}
        <Text size="sm" c="dimmed">
          {t(($) => $.suppressions.createDescription)}
        </Text>
        <form.AppField name="channel">
          {(field) => (
            <field.RadioGroupField label={t(($) => $.suppressions.channelLabel)} withBlockChildren>
              <Stack gap="xs">
                {Object.entries(channelNames).map(([value, label]) => (
                  <Radio key={value} value={value} label={label} />
                ))}
              </Stack>
            </field.RadioGroupField>
          )}
        </form.AppField>
        <form.AppField name="destination">
          {(field) => (
            <field.TextField
              label={destination.label(t)}
              description={destination.hint(t)}
              placeholder={destination.placeholder}
              type={destination.type}
              withAsterisk
              data-autofocus
            />
          )}
        </form.AppField>
        <Button type="submit" loading={mutation.isPending}>
          {t(($) => $.suppressions.create)}
        </Button>
      </Stack>
      <form.AppForm>
        <form.LeaveGuard message={t(($) => $.leave.message)} pending={mutation.isPending} />
      </form.AppForm>
    </SaveForm>
  )
}
