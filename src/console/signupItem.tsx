import {
  Alert,
  Box,
  Button,
  Card,
  DataList,
  EmptyState,
  Group,
  Menu,
  Stack,
  Switch,
  Tabs,
  Text,
  Title,
} from '@mantine/core'
import { IconTrash } from '@tabler/icons-react'
import { useSelector } from '@tanstack/react-form'
import { useSuspenseQuery } from '@tanstack/react-query'
import { useNavigate } from '@tanstack/react-router'
import { useTranslation } from 'react-i18next'
import * as z from 'zod'

import { DataTable } from '../components/DataTable.tsx'
import { Icon } from '../components/Icon.tsx'
import { LegalMarkdown } from '../components/LegalMarkdown.tsx'
import { PageHeader } from '../components/PageHeader.tsx'
import { QueryBoundary } from '../components/QueryBoundary.tsx'
import { ResourceActionsMenu } from '../components/ResourceActionsMenu.tsx'
import { AnchorLink } from '../components/RouterLink.tsx'
import { PageSkeleton } from '../components/Skeletons.tsx'
import { StatusIndicator } from '../components/StatusIndicator.tsx'
import { refusedBy } from '../forms/refusals.ts'
import type { Refused } from '../forms/refusals.ts'
import { SaveForm } from '../forms/SaveForm.tsx'
import { useAppForm } from '../forms/useAppForm.ts'
import {
  SignupItemTitle as zSignupItemTitle,
  StaffLegalDocumentPublishInput as zStaffLegalDocumentPublishInput,
} from '../generated/staff-orval/forms.ts'
import { SignupItemKind, StaffPermission } from '../generated/staff-orval/models.ts'
import type { StaffSignupItemResource } from '../generated/staff-orval/models.ts'
import {
  getStaffSignUpItemsListVersionsSuspenseQueryOptions,
  getStaffSignUpItemsGetSuspenseQueryOptions,
  useStaffSignUpItemsUpdate,
  useStaffSignUpItemsDelete,
  useStaffSignUpItemsSaveDraft,
  useStaffSignUpItemsCreateVersion,
} from '../generated/staff-orval/staffmember-signup-items/staffmember-signup-items.ts'
import { useConfirmation } from '../hooks/useConfirmation.tsx'
import { useMutationFeedback } from '../hooks/useMutationFeedback.ts'
import { Route as consoleSignupItemsRoute } from '../routes/console/_authed/sign-up-items.tsx'
import { Route as consoleSignupItemRoute } from '../routes/console/_authed/sign-up-items_.$itemId.tsx'
import { Route as legalDocumentRoute } from '../routes/legal.$key.tsx'
import { formatDateTime } from './format.ts'
import { useStaffAccess } from './useStaffAccess.ts'

// The update of the title alone: the update leaves out what it does not change.
const titleSchema = z.object({ title: zSignupItemTitle })

// The title the sign-up form shows: changing it is not a new version of the document. A save
// resets the form to the title the server stored (trimmed).
function TitleForm({ item }: { item: StaffSignupItemResource }) {
  const actionFeedback = useMutationFeedback()

  const { t } = useTranslation()
  const form = useAppForm({
    defaultValues: { title: item.title },
    validators: {
      onDynamic: titleSchema,
      onSubmitAsync: async ({ value, formApi }): Promise<Refused> =>
        refusedBy(formApi, save(value)),
    },
  })
  const mutation = useStaffSignUpItemsUpdate({
    mutation: {
      onSuccess: (updated) => {
        actionFeedback.success(t(($) => $.console.signupItem.titleSaved))
        form.reset({ title: updated.title })
      },
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.console.signupItem.titleError),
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
      <form.AppField name="title">
        {(field) => (
          <field.TextField
            label={t(($) => $.console.signupItem.titleLabel)}
            description={t(($) => $.console.signupItem.titleDescription)}
            miw={260}
            inputContainer={(input) => (
              <Group gap="xs" wrap="nowrap">
                <Box flex={1}>{input}</Box>
                <Button type="submit" variant="default" loading={mutation.isPending}>
                  {t(($) => $.console.signupItem.saveTitle)}
                </Button>
              </Group>
            )}
          />
        )}
      </form.AppField>
    </SaveForm>
  )
}

// Delete the item: it leaves the sign-up form, its public page and the list, and cannot be put
// back, so the page goes back to the list. As it cannot be undone, the item's key is typed first
// (docs/standards/ui.md, "Deleting"). It is the last item of the page's actions menu, red: a
// destructive action never stands in view (docs/standards/ui.md, "Page header").
function DeleteItem({ item }: { item: StaffSignupItemResource }) {
  const actionFeedback = useMutationFeedback()

  const { t } = useTranslation()
  const confirm = useConfirmation()
  const navigate = useNavigate()
  const mutation = useStaffSignUpItemsDelete({
    mutation: {
      onSuccess: async () => {
        actionFeedback.success(t(($) => $.console.signupItem.deleteDone))
        return navigate({ to: consoleSignupItemsRoute.to })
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

// Every published version with who published it and when, the current one first. Its own boundary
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
      getRowId={(version) => version.label}
      emptyState={<EmptyState title={t(($) => $.console.signupItem.noVersions)} />}
      columns={[
        { accessorKey: 'label', header: t(($) => $.console.signupItem.versionColumns.label) },
        {
          id: 'publishedBy',
          header: t(($) => $.console.signupItem.versionColumns.publishedBy),
          accessorFn: (version) => version.publishedBy.email,
        },
        {
          id: 'publishedAt',
          header: t(($) => $.console.signupItem.versionColumns.publishedAt),
          cell: ({ row: { original: version } }) => formatDateTime(version.publishedAt),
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

// The draft of the next version: Markdown written and saved freely, seen by no visitor until it
// is published. Publishing takes the saved draft, so it waits while the text differs from it; a
// save resets the editor to the draft the server stored.
function DraftEditor({ item }: { item: StaffSignupItemResource }) {
  const actionFeedback = useMutationFeedback()

  const { t } = useTranslation()
  const form = useAppForm({
    defaultValues: { draft: item.draft },
    validators: {
      onSubmitAsync: async ({ value, formApi }): Promise<Refused> =>
        refusedBy(formApi, save(value)),
    },
  })
  const mutation = useStaffSignUpItemsSaveDraft({
    mutation: {
      onSuccess: (updated) => {
        actionFeedback.success(t(($) => $.console.signupItem.draftSaved))
        form.reset({ draft: updated.draft })
      },
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.console.signupItem.draftError),
          form,
        ),
    },
  })
  async function save(body: typeof form.state.values) {
    await mutation.mutateAsync({ signUpItemId: item.id, data: body })
  }
  // isDirty stays once the text changed, even when it is typed back; this follows the values.
  const unsaved = useSelector(form.store, (state) => !state.isDefaultValue)

  return (
    <Stack>
      <SaveForm form={form} pending={mutation.isPending}>
        <Stack>
          <Tabs defaultValue="write">
            <Tabs.List>
              <Tabs.Tab value="write">{t(($) => $.console.signupItem.write)}</Tabs.Tab>
              <Tabs.Tab value="preview">{t(($) => $.console.signupItem.preview)}</Tabs.Tab>
            </Tabs.List>
            <Tabs.Panel value="write" pt="sm">
              <form.AppField name="draft">
                {(field) => (
                  <field.TextareaField
                    label={t(($) => $.console.signupItem.draftLabel)}
                    description={t(($) => $.console.signupItem.draftDescription)}
                    autosize
                    minRows={12}
                  />
                )}
              </form.AppField>
            </Tabs.Panel>
            <Tabs.Panel value="preview" pt="sm">
              <Card withBorder padding="lg">
                <form.Subscribe selector={(state) => state.values.draft}>
                  {(markdown) => <LegalMarkdown markdown={markdown} />}
                </form.Subscribe>
              </Card>
            </Tabs.Panel>
          </Tabs>
          <Group justify="flex-end">
            <Button type="submit" variant="default" loading={mutation.isPending}>
              {t(($) => $.console.signupItem.saveDraft)}
            </Button>
          </Group>
        </Stack>
      </SaveForm>
      <PublishForm item={item} unsaved={unsaved} />
    </Stack>
  )
}

// Publish the saved draft under a label: an immutable version that sign-up asks for at once; Users
// who signed up before are asked nothing (ADR 0062).
function PublishForm({ item, unsaved }: { item: StaffSignupItemResource; unsaved: boolean }) {
  const actionFeedback = useMutationFeedback()

  const { t } = useTranslation()
  const form = useAppForm({
    defaultValues: { label: '' },
    validators: {
      onDynamic: zStaffLegalDocumentPublishInput,
      onSubmitAsync: async ({ value, formApi }): Promise<Refused> =>
        refusedBy(formApi, save(value)),
    },
  })
  const mutation = useStaffSignUpItemsCreateVersion({
    mutation: {
      onSuccess: () => {
        actionFeedback.success(t(($) => $.console.signupItem.published))
        form.reset()
      },
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.console.signupItem.publishError),
          form,
        ),
    },
  })
  async function save(body: typeof form.state.values) {
    await mutation.mutateAsync({ signUpItemId: item.id, data: body })
  }
  return (
    <SaveForm form={form} pending={mutation.isPending}>
      <Stack gap="xs">
        <form.AppField name="label">
          {(field) => (
            <field.TextField
              label={t(($) => $.console.signupItem.labelLabel)}
              description={t(($) => $.console.signupItem.labelDescription)}
              inputContainer={(input) => (
                <Group gap="xs" wrap="nowrap">
                  <Box flex={1}>{input}</Box>
                  <Button
                    type="submit"
                    loading={mutation.isPending}
                    disabled={item.draft.trim() === '' || unsaved}
                  >
                    {t(($) => $.console.signupItem.publish)}
                  </Button>
                </Group>
              )}
            />
          )}
        </form.AppField>
        {unsaved ? (
          <Text size="xs" c="dimmed">
            {t(($) => $.console.signupItem.saveBeforePublishing)}
          </Text>
        ) : null}
      </Stack>
    </SaveForm>
  )
}

// A Sign-up item and its Legal document (ADR 0062): the draft, its publishing, and the version in
// effect with a link to its public page. A deleted item is read-only (ADR 0100): only its versions
// are shown.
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
        title={item.title}
        rightSection={
          deleted ? (
            <StatusIndicator type="stopped">
              {t(($) => $.console.signupItem.deleted)}
            </StatusIndicator>
          ) : null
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
        <DataList.Item>
          <DataList.ItemLabel>{t(($) => $.console.signupItems.columns.key)}</DataList.ItemLabel>
          <DataList.ItemValue>{item.key}</DataList.ItemValue>
        </DataList.Item>
      </DataList>
      {item.discardedAt ? (
        <Alert color="gray" variant="light">
          {t(($) => $.console.signupItem.deletedDescription, {
            date: formatDateTime(item.discardedAt),
          })}
        </Alert>
      ) : null}
      {canEdit && <TitleForm item={item} />}
      {canEdit && item.kind === SignupItemKind.optional_consent ? (
        <MailingsSwitch item={item} />
      ) : null}
      <Card withBorder>
        <Stack gap="xs">
          {item.currentVersion ? (
            <>
              <Text>
                {t(($) => $.console.signupItem.currentVersion, {
                  label: item.currentVersion.label,
                  date: formatDateTime(item.currentVersion.publishedAt),
                })}
              </Text>
              <AnchorLink to={legalDocumentRoute.to} params={{ key: item.key }} target="_blank">
                {t(($) => $.console.signupItem.publicPage)}
              </AnchorLink>
            </>
          ) : (
            <Text c="dimmed">{t(($) => $.console.signupItem.noVersion)}</Text>
          )}
        </Stack>
      </Card>
      {deleted ? null : (
        <Card withBorder>
          <Stack>
            <Title order={2}>{t(($) => $.console.signupItem.draftTitle)}</Title>
            {canEdit ? <DraftEditor item={item} /> : <LegalMarkdown markdown={item.draft} />}
          </Stack>
        </Card>
      )}
      <Card withBorder>
        <Stack>
          <Title order={2}>{t(($) => $.console.signupItem.versionsTitle)}</Title>
          <VersionHistory itemId={item.id} />
        </Stack>
      </Card>
    </Stack>
  )
}
