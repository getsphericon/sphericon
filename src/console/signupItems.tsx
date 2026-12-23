import { ActionIcon, Badge, Button, EmptyState, Group, Stack, Text } from '@mantine/core'
import { IconArrowDown, IconArrowUp } from '@tabler/icons-react'
import { useSelector } from '@tanstack/react-form'
import { useSuspenseQuery } from '@tanstack/react-query'
import { linkOptions, Outlet, useNavigate } from '@tanstack/react-router'
import { useTranslation } from 'react-i18next'
import * as z from 'zod'

import { DataTable } from '../components/DataTable.tsx'
import { Icon } from '../components/Icon.tsx'
import { EmptyAddLink, AddButtonLink, PageHeader } from '../components/PageHeader.tsx'
import { QueryBoundary } from '../components/QueryBoundary.tsx'
import { RoutedDialog } from '../components/RoutedDialog.tsx'
import { RowLink } from '../components/RowLink.tsx'
import { TableSkeleton } from '../components/Skeletons.tsx'
import { StatusIndicator } from '../components/StatusIndicator.tsx'
import { refusedBy } from '../forms/refusals.ts'
import type { Refused } from '../forms/refusals.ts'
import { SaveForm } from '../forms/SaveForm.tsx'
import { useAppForm } from '../forms/useAppForm.ts'
import {
  SignupItemKind as zSignupItemKind,
  StaffSignupItemInput as zStaffSignupItemInput,
} from '../generated/staff-orval/forms.ts'
import { SignupItemKind, StaffPermission } from '../generated/staff-orval/models.ts'
import type {
  StaffSignupItemInput,
  StaffSignupItemResource,
} from '../generated/staff-orval/models.ts'
import {
  getStaffSignUpItemsListSuspenseQueryOptions,
  useStaffSignUpItemsCreate,
  useStaffSignUpItemOrderReplace,
} from '../generated/staff-orval/staffmember-signup-items/staffmember-signup-items.ts'
import { useMutationFeedback } from '../hooks/useMutationFeedback.ts'
import { Route as newRoute } from '../routes/console/_authed/sign-up-items.new.tsx'
import { Route as listRoute } from '../routes/console/_authed/sign-up-items.tsx'
import { Route as consoleSignupItemRoute } from '../routes/console/_authed/sign-up-items_.$itemId.tsx'
import { useStaffAccess } from './useStaffAccess.ts'

const KINDS = zSignupItemKind.options

// Add a Sign-up item: its key (never changed, the address of its public page), title and kind,
// and whether an optional consent stands for consent to the operator's mailings. The kind starts
// unchosen (null), which the generated enum then reports as missing; the mailings consent is a
// checkbox, false until it is ticked, and the server reads it of an optional consent only.
const addItemSchema = zStaffSignupItemInput.extend({
  kind: z.custom<SignupItemKind | null>().pipe(zSignupItemKind),
  mailingsConsent: z.boolean(),
})

const blankItem: z.input<typeof addItemSchema> = {
  key: '',
  title: '',
  kind: null,
  mailingsConsent: false,
}

function AddItemForm({ onClose }: { onClose: (options: { replace: boolean }) => void }) {
  const actionFeedback = useMutationFeedback()

  const { t } = useTranslation()
  const canRead = useStaffAccess()(StaffPermission.signup_itemsread)
  const navigate = useNavigate()
  const form = useAppForm({
    defaultValues: blankItem,
    validators: {
      onDynamic: addItemSchema,
      // The schema refused an unchosen kind before the submit gets here: the check only narrows it.
      onSubmitAsync: async ({ value, formApi }): Promise<Refused> => {
        const { kind } = value
        return refusedBy(formApi, kind === null ? undefined : save({ ...value, kind }))
      },
    },
  })
  const mutation = useStaffSignUpItemsCreate({
    mutation: {
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.console.signupItems.add.error),
          form,
        ),
    },
  })
  // The form's submit and the mutation each name the other: a function declaration is hoisted.
  async function save(body: StaffSignupItemInput) {
    // Not run once the dialog is gone (docs/architecture/frontend.md, "A routed dialog").
    await mutation.mutateAsync(
      { data: body },
      {
        onSuccess: (created) => {
          if (canRead) {
            void navigate({
              to: consoleSignupItemRoute.to,
              params: { itemId: created.id },
              replace: true,
              ignoreBlocker: true,
            })
          } else {
            onClose({ replace: true })
          }
        },
      },
    )
  }
  // Still pending once sent, until the item's page opens.
  const pending = mutation.isPending || mutation.isSuccess
  const optional = useSelector(
    form.store,
    (state) => state.values.kind === SignupItemKind.optional_consent,
  )

  return (
    <SaveForm form={form} pending={pending}>
      <Stack>
        <Group grow align="flex-start" wrap="wrap">
          <form.AppField name="key">
            {(field) => (
              <field.TextField
                label={t(($) => $.console.signupItems.add.keyLabel)}
                description={t(($) => $.console.signupItems.add.keyDescription)}
                miw={200}
              />
            )}
          </form.AppField>
          <form.AppField name="title">
            {(field) => (
              <field.TextField label={t(($) => $.console.signupItems.add.titleLabel)} miw={200} />
            )}
          </form.AppField>
          <form.AppField name="kind">
            {(field) => (
              <field.SelectField
                label={t(($) => $.console.signupItems.add.kindLabel)}
                data={KINDS.map((k) => ({
                  value: k,
                  label: t(($) => $.console.signupItems.kind[k]),
                }))}
                miw={200}
              />
            )}
          </form.AppField>
        </Group>
        {optional ? (
          <form.AppField name="mailingsConsent">
            {(field) => (
              <field.CheckboxField
                label={t(($) => $.console.signupItems.mailingsLabel)}
                description={t(($) => $.console.signupItems.mailingsDescription)}
              />
            )}
          </form.AppField>
        ) : null}
        <Group justify="flex-end">
          <Button type="submit" loading={pending}>
            {t(($) => $.console.signupItems.add.submit)}
          </Button>
        </Group>
      </Stack>
      <form.AppForm>
        <form.LeaveGuard message={t(($) => $.leave.message)} pending={pending} />
      </form.AppForm>
    </SaveForm>
  )
}

// The ids of every item in their order, with the items at a and b swapped.
function swapped(items: StaffSignupItemResource[], a: number, b: number): string[] {
  const ids = items.map((item) => item.id)
  const first = ids[a]
  const second = ids[b]
  if (first === undefined || second === undefined) {
    return ids
  }
  return ids.with(a, second).with(b, first)
}

// Move an item one place up or down the sign-up form: the server takes the order of every item
// listed (a deleted one is not).
function MoveButtons({
  items,
  index,
  onMove,
  pending,
}: {
  items: StaffSignupItemResource[]
  index: number
  onMove: (ids: string[]) => void
  pending: boolean
}) {
  const { t } = useTranslation()
  const title = items[index]?.title ?? ''
  // The row opens the item; a move, a click on a button, stays on the list.
  const move = (by: number) => () => onMove(swapped(items, index, index + by))

  return (
    <Group gap={4} wrap="nowrap">
      <ActionIcon
        variant="subtle"
        aria-label={t(($) => $.console.signupItems.moveUp, { title })}
        disabled={pending || index === 0}
        onClick={move(-1)}
      >
        <Icon icon={IconArrowUp} />
      </ActionIcon>
      <ActionIcon
        variant="subtle"
        aria-label={t(($) => $.console.signupItems.moveDown, { title })}
        disabled={pending || index === items.length - 1}
        onClick={move(1)}
      >
        <Icon icon={IconArrowDown} />
      </ActionIcon>
    </Group>
  )
}

const signupItem = (record: StaffSignupItemResource) =>
  linkOptions({ to: consoleSignupItemRoute.to, params: { itemId: record.id } })

// The Sign-up items in the order of the sign-up form; the page's boundary shows the load and its
// failure. A reorder refetches the list under the rows already shown, so the table only says it
// is fetching.
function SignupItemsTable({ canWrite }: { canWrite: boolean }) {
  const actionFeedback = useMutationFeedback()

  const { t } = useTranslation()
  const listOptions = getStaffSignUpItemsListSuspenseQueryOptions()
  const itemsQuery = useSuspenseQuery(listOptions)
  const reorder = useStaffSignUpItemOrderReplace({
    mutation: {
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.console.signupItems.reorderError),
        ),
    },
  })
  const items = itemsQuery.data.items

  return (
    <DataTable
      refreshQueryKey={listOptions.queryKey}
      withTableBorder
      loading={itemsQuery.isFetching}
      loadingVariant="bar"
      data={items}
      getRowId={(record) => record.id}
      columns={[
        {
          id: 'position',
          header: t(($) => $.console.signupItems.columns.order),
          cell: ({ row }) =>
            canWrite ? (
              <MoveButtons
                items={items}
                index={row.index}
                pending={reorder.isPending}
                onMove={(ids) => reorder.mutate({ data: { ids } })}
              />
            ) : (
              row.original.position
            ),
        },
        {
          accessorKey: 'title',
          header: t(($) => $.console.signupItems.columns.title),
          cell: ({ row: { original: record } }) => (
            <Text size="sm">
              <RowLink link={signupItem(record)}>{record.title}</RowLink>
            </Text>
          ),
        },
        { accessorKey: 'key', header: t(($) => $.console.signupItems.columns.key) },
        {
          accessorKey: 'kind',
          header: t(($) => $.console.signupItems.columns.kind),
          cell: ({ row: { original: record } }) => (
            <Group gap="xs">
              <Text size="sm">{t(($) => $.console.signupItems.kind[record.kind])}</Text>
              {record.mailingsConsent ? (
                <Badge color="grape" variant="light">
                  {t(($) => $.console.signupItems.mailingsBadge)}
                </Badge>
              ) : null}
            </Group>
          ),
        },
        {
          id: 'currentVersion',
          header: t(($) => $.console.signupItems.columns.version),
          cell: ({ row: { original: record } }) =>
            record.currentVersion ? (
              <Text size="sm">{record.currentVersion.label}</Text>
            ) : (
              <StatusIndicator type="notStarted">
                {t(($) => $.console.signupItems.notPublished)}
              </StatusIndicator>
            ),
        },
      ]}
      rowClick={{ link: signupItem }}
      emptyState={
        <EmptyState title={t(($) => $.console.signupItems.empty)}>
          {canWrite && (
            <EmptyState.Actions>
              <EmptyAddLink
                label={t(($) => $.console.signupItems.add.submit)}
                to={newRoute.to}
                search
              />
            </EmptyState.Actions>
          )}
        </EmptyState>
      }
    />
  )
}

// NewSignupItemModal is the form of a new item over the list, at an address of its own (ADR 0348).
export function NewSignupItemModal() {
  const { t } = useTranslation()
  const canWrite = useStaffAccess()(StaffPermission.signup_itemswrite)
  return (
    <RoutedDialog
      list={listRoute.to}
      title={t(($) => $.console.signupItems.add.title)}
      allowed={canWrite}
      missingMessage={t(($) => $.console.missingPermission)}
    >
      {(close) => <AddItemForm onClose={close} />}
    </RoutedDialog>
  )
}

// The Instance's Sign-up items (ADR 0062): a row opens the item and its Legal document. The dialog
// that adds one, the child route, sits outside the list's boundary, so it stays usable when the list
// fails to load.
export function ConsoleSignupItemsPage() {
  const { t } = useTranslation()
  const can = useStaffAccess()
  const canWrite = can(StaffPermission.signup_itemswrite)

  return (
    <Stack>
      <PageHeader title={t(($) => $.console.signupItems.title)}>
        {canWrite && (
          <AddButtonLink
            label={t(($) => $.console.signupItems.add.submit)}
            to={newRoute.to}
            search
          />
        )}
      </PageHeader>

      {can(StaffPermission.signup_itemsread) && (
        <QueryBoundary
          fallback={<TableSkeleton />}
          errorTitle={t(($) => $.console.signupItems.loadError)}
        >
          <SignupItemsTable canWrite={canWrite} />
        </QueryBoundary>
      )}
      <Outlet />
    </Stack>
  )
}
