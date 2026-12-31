import {
  Alert,
  Button,
  Card,
  DataList,
  EmptyState,
  Group,
  Menu,
  Stack,
  Switch,
  Text,
  Title,
} from '@mantine/core'
import { IconTrash } from '@tabler/icons-react'
import { useSuspenseQuery } from '@tanstack/react-query'
import { useNavigate } from '@tanstack/react-router'
import { useTranslation } from 'react-i18next'
import * as z from 'zod'

import { DataTable } from '../components/DataTable.tsx'
import { Icon } from '../components/Icon.tsx'
import { PageHeader } from '../components/PageHeader.tsx'
import { QueryBoundary } from '../components/QueryBoundary.tsx'
import { ResourceActionsMenu } from '../components/ResourceActionsMenu.tsx'
import { AnchorLink } from '../components/RouterLink.tsx'
import { SignupLine } from '../components/SignupLine.tsx'
import { PageSkeleton } from '../components/Skeletons.tsx'
import { StatusIndicator } from '../components/StatusIndicator.tsx'
import { refusedBy } from '../forms/refusals.ts'
import type { Refused } from '../forms/refusals.ts'
import { SaveForm } from '../forms/SaveForm.tsx'
import { useAppForm } from '../forms/useAppForm.ts'
import { SignupItemLine as zSignupItemLine } from '../generated/staff-orval/forms.ts'
import { SignupItemKind, StaffPermission } from '../generated/staff-orval/models.ts'
import type { StaffSignupItemResource } from '../generated/staff-orval/models.ts'
import {
  getStaffSignUpItemsListVersionsSuspenseQueryOptions,
  getStaffSignUpItemsGetSuspenseQueryOptions,
  useStaffSignUpItemsUpdate,
  useStaffSignUpItemsDelete,
} from '../generated/staff-orval/staffmember-signup-items/staffmember-signup-items.ts'
import { useConfirmation } from '../hooks/useConfirmation.tsx'
import { useMutationFeedback } from '../hooks/useMutationFeedback.ts'
import { useStillHere } from '../hooks/useStillHere.ts'
import { Route as consoleSignupItemsRoute } from '../routes/console/_authed/sign-up-items.tsx'
import { Route as consoleSignupItemRoute } from '../routes/console/_authed/sign-up-items_.$itemId.tsx'
import { formatDateTime } from './format.ts'
import { NoLineStatus } from './NoLineStatus.tsx'
import { SignupLineFields } from './SignupLineFields.tsx'
import { useStaffAccess } from './useStaffAccess.ts'

// The update of the line alone: the update leaves out what it does not change.
const lineSchema = z.object({ line: zSignupItemLine })

// The line sign-up shows: a save that changes it is the next version, which new sign-ups are asked
// at once; Users who signed up before are asked nothing (ADR 0062). A save resets the form to the
// line the server stored (trimmed).
function LineForm({ item }: { item: StaffSignupItemResource }) {
  const actionFeedback = useMutationFeedback()

  const { t } = useTranslation()
  const form = useAppForm({
    defaultValues: { line: item.currentVersion?.line ?? '' },
    validators: {
      onDynamic: lineSchema,
      onSubmitAsync: async ({ value, formApi }): Promise<Refused> =>
        refusedBy(formApi, save(value)),
    },
  })
  const mutation = useStaffSignUpItemsUpdate({
    mutation: {
      onSuccess: (updated) => {
        actionFeedback.success(t(($) => $.console.signupItem.lineSaved))
        form.reset({ line: updated.currentVersion?.line ?? '' })
      },
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.console.signupItem.lineError),
          form,
        ),
    },
  })
  // The form's submit and the mutation each name the other: a function declaration is hoisted.
  async function save(body: typeof form.state.values) {
    await mutation.mutateAsync({ signUpItemId: item.id, data: body })
  }

  return (
    <SaveForm form={form} pending={mutation.isPending}>
      <Stack>
        <SignupLineFields form={form} fields={{ line: 'line' }} />
        <Group justify="flex-end">
          <Button type="submit" loading={mutation.isPending}>
            {t(($) => $.console.signupItem.saveLine)}
          </Button>
        </Group>
      </Stack>
      <form.AppForm>
        <form.LeaveGuard message={t(($) => $.leave.message)} pending={mutation.isPending} />
      </form.AppForm>
    </SaveForm>
  )
}

// Delete the item: it leaves the sign-up form and the list, and cannot be put back, so the page goes back to the list. As it cannot be undone, the item's key is typed first
// (docs/standards/ui.md, "Deleting"). It is the last item of the page's actions menu, red: a
// destructive action never stands in view (docs/standards/ui.md, "Page header").
function DeleteItem({ item }: { item: StaffSignupItemResource }) {
  const actionFeedback = useMutationFeedback()

  const { t } = useTranslation()
  const confirm = useConfirmation()
  const navigate = useNavigate()
  const stillHere = useStillHere()
  const mutation = useStaffSignUpItemsDelete({
    mutation: {
      onSuccess: async () => {
        actionFeedback.success(t(($) => $.console.signupItem.deleteDone))
        if (stillHere()) {
          // The line half typed goes with the item.
          await navigate({ to: consoleSignupItemsRoute.to, ignoreBlocker: true })
        }
      },
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.console.signupItem.deleteError),
        ),
    },
  })

  return (
    <Menu.Item
      leftSection={<Icon icon={IconTrash} />}
      disabled={mutation.isPending}
      onClick={() =>
        confirm({
          title: t(($) => $.console.signupItem.deleteTitle),
          description: t(($) => $.console.signupItem.deleteDescription),
          confirmLabel: t(($) => $.console.signupItem.delete),
          typedName: item.key,
          onConfirm: () => mutation.mutate({ signUpItemId: item.id }),
        })
      }
    >
      {t(($) => $.console.signupItem.delete)}
    </Menu.Item>
  )
}

// Every version of the line with who saved it and when, the current one first. Its own boundary
// keeps a failed load inside the card instead of replacing the page.
function VersionHistory({ itemId }: { itemId: string }) {
  const { t } = useTranslation()
  return (
    <QueryBoundary
      fallback={<PageSkeleton />}
      errorTitle={t(($) => $.console.signupItem.versionsLoadError)}
    >
      <VersionTable itemId={itemId} />
    </QueryBoundary>
  )
}

function VersionTable({ itemId }: { itemId: string }) {
  const { t } = useTranslation()
  const options = getStaffSignUpItemsListVersionsSuspenseQueryOptions(itemId)
  const versions = useSuspenseQuery(options).data.items
  return (
    <DataTable
      refreshQueryKey={options.queryKey}
      rowClick="none"
      data={versions}
      getRowId={(version) => String(version.number)}
      emptyState={<EmptyState title={t(($) => $.console.signupItem.noVersions)} />}
      columns={[
        { accessorKey: 'number', header: t(($) => $.console.signupItem.versionColumns.number) },
        {
          accessorKey: 'line',
          header: t(($) => $.console.signupItem.versionColumns.line),
          cell: ({ row: { original: version } }) => <SignupLine line={version.line} />,
        },
        {
          id: 'createdBy',
          header: t(($) => $.console.signupItem.versionColumns.createdBy),
          accessorFn: (version) => version.createdBy.email,
        },
        {
          accessorKey: 'createdAt',
          header: t(($) => $.console.signupItem.versionColumns.createdAt),
          cell: ({ row: { original: version } }) => formatDateTime(version.createdAt),
        },
      ]}
    />
  )
}

// Whether the optional consent stands for consent to the operator's mailings: one item at most,
// which the server enforces.
function MailingsSwitch({ item }: { item: StaffSignupItemResource }) {
  const actionFeedback = useMutationFeedback()

  const { t } = useTranslation()
  const mutation = useStaffSignUpItemsUpdate({
    mutation: {
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.console.signupItem.mailingsError),
        ),
    },
  })

  return (
    <Stack gap={4}>
      <Switch
        label={t(($) => $.console.signupItems.mailingsLabel)}
        checked={item.mailingsConsent}
        disabled={mutation.isPending}
        onChange={(event) =>
          mutation.mutate({
            signUpItemId: item.id,
            data: { mailingsConsent: event.currentTarget.checked },
          })
        }
      />
      <Text size="xs" c="dimmed">
        {t(($) => $.console.signupItems.mailingsDescription)}
      </Text>
    </Stack>
  )
}

// A Sign-up item (ADR 0062, ADR 0407): its line, with the form that changes it, and the versions of
// the line. A deleted item is read-only (ADR 0100): only its versions are shown.
export function ConsoleSignupItemPage() {
  const { t } = useTranslation()
  return (
    <QueryBoundary
      fallback={<PageSkeleton />}
      errorTitle={t(($) => $.console.signupItem.loadError)}
    >
      <ConsoleSignupItem />
    </QueryBoundary>
  )
}

function ConsoleSignupItem() {
  const { t } = useTranslation()
  const { itemId } = consoleSignupItemRoute.useParams()
  const item = useSuspenseQuery(getStaffSignUpItemsGetSuspenseQueryOptions(itemId)).data
  const deleted = item.discardedAt !== undefined
  const canEdit = useStaffAccess()(StaffPermission.signup_itemswrite) && !deleted

  return (
    <Stack>
      <PageHeader
        title={item.key}
        rightSection={
          deleted ? (
            <StatusIndicator type="stopped">
              {t(($) => $.console.signupItem.deleted)}
            </StatusIndicator>
          ) : (
            item.currentVersion === undefined && <NoLineStatus />
          )
        }
        trail={
          <AnchorLink to={consoleSignupItemsRoute.to}>
            {t(($) => $.console.nav.signupItems)}
          </AnchorLink>
        }
      >
        {canEdit && (
          <ResourceActionsMenu label={t(($) => $.console.signupItem.actions)}>
            <DeleteItem item={item} />
          </ResourceActionsMenu>
        )}
      </PageHeader>
      <DataList>
        <DataList.Item>
          <DataList.ItemLabel>{t(($) => $.console.signupItems.columns.kind)}</DataList.ItemLabel>
          <DataList.ItemValue>{t(($) => $.console.signupItems.kind[item.kind])}</DataList.ItemValue>
        </DataList.Item>
      </DataList>
      {item.discardedAt ? (
        <Alert color="gray" variant="light">
          {t(($) => $.console.signupItem.deletedDescription, {
            date: formatDateTime(item.discardedAt),
          })}
        </Alert>
      ) : null}
      {canEdit && <LineForm item={item} />}
      {canEdit && item.kind === SignupItemKind.optional_consent ? (
        <MailingsSwitch item={item} />
      ) : null}
      <Card withBorder>
        <Stack>
          <Title order={2}>{t(($) => $.console.signupItem.versionsTitle)}</Title>
          <VersionHistory itemId={item.id} />
        </Stack>
      </Card>
    </Stack>
  )
}
