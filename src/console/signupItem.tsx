import {
  Alert,
  Badge,
  Button,
  Card,
  Group,
  Menu,
  Stack,
  Switch,
  Table,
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

import { LegalMarkdown } from '../components/LegalMarkdown.tsx'
import { PageHeader } from '../components/PageHeader.tsx'
import { QueryBoundary } from '../components/QueryBoundary.tsx'
import { ResourceActionsMenu } from '../components/ResourceActionsMenu.tsx'
import { AnchorLink } from '../components/RouterLink.tsx'
import { PageSkeleton } from '../components/Skeletons.tsx'
import { TableRefresh } from '../components/TableRefresh.tsx'
import { SaveForm } from '../forms/SaveForm.tsx'
import { showFieldErrors } from '../forms/showFieldErrors.ts'
import { useAppForm } from '../forms/useAppForm.ts'
import {
  staffSignupItemsGetOptions,
  staffSignupItemsListVersionsOptions,
  staffSignupItemsDeleteMutation,
  staffSignupItemsPublishMutation,
  staffSignupItemsSaveDraftMutation,
  staffSignupItemsUpdateMutation,
} from '../generated/staff/@tanstack/react-query.gen.ts'
import { SignupItemKind } from '../generated/staff/types.gen.ts'
import type { StaffSignupItemResource } from '../generated/staff/types.gen.ts'
import { zSignupItemTitle, zStaffLegalDocumentPublishInput } from '../generated/staff/zod.gen.ts'
import { useConfirmation } from '../hooks/useConfirmation.tsx'
import { useResourceMutation } from '../hooks/useResourceMutation.ts'
import { Route as consoleSignupItemRoute } from '../routes/console/_authed/signup-items.$itemId.tsx'
import { Route as consoleSignupItemsRoute } from '../routes/console/_authed/signup-items.index.tsx'
import { Route as legalDocumentRoute } from '../routes/legal.$key.tsx'
import { formatDateTime } from './format.ts'

// The update of the title alone: the update leaves out what it does not change.
const titleSchema = z.object({ title: zSignupItemTitle })

// The title the sign-up form shows: changing it is not a new version of the document. A save
// resets the form to the title the server stored (trimmed).
function TitleForm({ item }: { item: StaffSignupItemResource }) {
  const { t } = useTranslation()
  const form = useAppForm({
    defaultValues: { title: item.title },
    validators: { onChange: titleSchema },
    onSubmit: ({ value }) => save(value),
  })
  const mutation = useResourceMutation({
    mutation: staffSignupItemsUpdateMutation(),
    successMessage: t(($) => $.console.signupItem.titleSaved),
    errorTitle: t(($) => $.console.signupItem.titleError),
    form: { showFieldErrors: (error) => showFieldErrors(form, error) },
    onDone: (updated) => form.reset({ title: updated.title }),
  })
  // The form's submit and the mutation each name the other: a function declaration is hoisted.
  function save(body: typeof form.state.values) {
    mutation.mutate({ path: { id: item.id }, body })
  }

  return (
    <SaveForm form={form} pending={mutation.isPending}>
      <Group align="flex-end">
        <form.AppField name="title">
          {(field) => (
            <field.TextField
              label={t(($) => $.console.signupItem.titleLabel)}
              description={t(($) => $.console.signupItem.titleDescription)}
              miw={260}
            />
          )}
        </form.AppField>
        <Button type="submit" variant="default" loading={mutation.isPending}>
          {t(($) => $.console.signupItem.saveTitle)}
        </Button>
      </Group>
    </SaveForm>
  )
}

// Delete the item: it leaves the sign-up form, its public page and the list, and cannot be put
// back, so the page goes back to the list. As it cannot be undone, the item's key is typed first
// (docs/standards/ui.md, "Deleting"). It is the last item of the page's actions menu, red: a
// destructive action never stands in view (docs/standards/ui.md, "Page header").
function DeleteItem({ item }: { item: StaffSignupItemResource }) {
  const { t } = useTranslation()
  const confirm = useConfirmation()
  const navigate = useNavigate()
  const mutation = useResourceMutation({
    mutation: staffSignupItemsDeleteMutation(),
    successMessage: t(($) => $.console.signupItem.deleteDone),
    errorTitle: t(($) => $.console.signupItem.deleteError),
    onDone: async () => navigate({ to: consoleSignupItemsRoute.to }),
  })

  return (
    <Menu.Item
      color="red"
      leftSection={<IconTrash size={16} />}
      disabled={mutation.isPending}
      onClick={() =>
        confirm({
          title: t(($) => $.console.signupItem.deleteTitle),
          description: t(($) => $.console.signupItem.deleteDescription),
          confirmLabel: t(($) => $.console.signupItem.delete),
          typedName: item.key,
          onConfirm: () => mutation.mutate({ path: { id: item.id } }),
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
  const versions = useSuspenseQuery(staffSignupItemsListVersionsOptions({ path: { id: itemId } }))
    .data.items
  if (versions.length === 0) {
    return <Text c="dimmed">{t(($) => $.console.signupItem.noVersions)}</Text>
  }

  return (
    <Table.ScrollContainer minWidth={400}>
      <Table>
        <Table.Thead>
          <Table.Tr>
            <Table.Th>{t(($) => $.console.signupItem.versionColumns.label)}</Table.Th>
            <Table.Th>{t(($) => $.console.signupItem.versionColumns.publishedBy)}</Table.Th>
            <Table.Th>{t(($) => $.console.signupItem.versionColumns.publishedAt)}</Table.Th>
          </Table.Tr>
        </Table.Thead>
        <Table.Tbody>
          {versions.map((version) => (
            <Table.Tr key={version.label}>
              <Table.Td>{version.label}</Table.Td>
              <Table.Td>{version.publishedBy.email}</Table.Td>
              <Table.Td>{formatDateTime(version.publishedAt)}</Table.Td>
            </Table.Tr>
          ))}
        </Table.Tbody>
      </Table>
    </Table.ScrollContainer>
  )
}

// Whether the optional consent stands for consent to the operator's mailings: one item at most,
// which the server enforces.
function MailingsSwitch({ item }: { item: StaffSignupItemResource }) {
  const { t } = useTranslation()
  const mutation = useResourceMutation({
    mutation: staffSignupItemsUpdateMutation(),
    errorTitle: t(($) => $.console.signupItem.mailingsError),
  })

  return (
    <Stack gap={4}>
      <Switch
        label={t(($) => $.console.signupItems.mailingsLabel)}
        checked={item.mailingsConsent}
        disabled={mutation.isPending}
        onChange={(event) =>
          mutation.mutate({
            path: { id: item.id },
            body: { mailingsConsent: event.currentTarget.checked },
          })
        }
      />
      <Text size="xs" c="dimmed">
        {t(($) => $.console.signupItems.mailingsDescription)}
      </Text>
    </Stack>
  )
}

// The draft as the editor holds it: an item with no draft yet starts from an empty text.
function draftOf(item: StaffSignupItemResource) {
  return { markdown: item.draft ?? '' }
}

// The draft of the next version: Markdown written and saved freely, seen by no visitor until it
// is published. Publishing takes the saved draft, so it waits while the text differs from it; a
// save resets the editor to the draft the server stored.
function DraftEditor({ item }: { item: StaffSignupItemResource }) {
  const { t } = useTranslation()
  const form = useAppForm({
    defaultValues: draftOf(item),
    onSubmit: ({ value }) => save(value),
  })
  const mutation = useResourceMutation({
    mutation: staffSignupItemsSaveDraftMutation(),
    successMessage: t(($) => $.console.signupItem.draftSaved),
    errorTitle: t(($) => $.console.signupItem.draftError),
    form: { showFieldErrors: (error) => showFieldErrors(form, error) },
    onDone: (updated) => form.reset(draftOf(updated)),
  })
  function save(body: typeof form.state.values) {
    mutation.mutate({ path: { id: item.id }, body })
  }
  const markdown = useSelector(form.store, (state) => state.values.markdown)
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
              <form.AppField name="markdown">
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
                <LegalMarkdown markdown={markdown} />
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
  const { t } = useTranslation()
  const form = useAppForm({
    defaultValues: { label: '' },
    validators: { onChange: zStaffLegalDocumentPublishInput },
    onSubmit: ({ value }) => save(value),
  })
  const mutation = useResourceMutation({
    mutation: staffSignupItemsPublishMutation(),
    successMessage: t(($) => $.console.signupItem.published),
    errorTitle: t(($) => $.console.signupItem.publishError),
    form: { showFieldErrors: (error) => showFieldErrors(form, error) },
    onDone: () => form.reset(),
  })
  function save(body: typeof form.state.values) {
    mutation.mutate({ path: { id: item.id }, body })
  }
  return (
    <SaveForm form={form} pending={mutation.isPending}>
      <Stack gap="xs">
        <Group align="flex-end">
          <form.AppField name="label">
            {(field) => (
              <field.TextField
                label={t(($) => $.console.signupItem.labelLabel)}
                description={t(($) => $.console.signupItem.labelDescription)}
              />
            )}
          </form.AppField>
          <Button
            type="submit"
            loading={mutation.isPending}
            disabled={item.draft === undefined || unsaved}
          >
            {t(($) => $.console.signupItem.publish)}
          </Button>
        </Group>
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
  const item = useSuspenseQuery(staffSignupItemsGetOptions({ path: { id: itemId } })).data
  const deleted = item.discardedAt !== undefined

  return (
    <Stack>
      <PageHeader
        title={item.title}
        rightSection={
          <>
            <Badge variant="light">{t(($) => $.console.signupItems.kind[item.kind])}</Badge>
            {deleted ? (
              <Badge color="gray" variant="outline">
                {t(($) => $.console.signupItem.deleted)}
              </Badge>
            ) : null}
          </>
        }
      >
        {deleted ? null : (
          <ResourceActionsMenu label={t(($) => $.console.signupItem.actions)}>
            <DeleteItem item={item} />
          </ResourceActionsMenu>
        )}
      </PageHeader>
      <Text size="sm" c="dimmed">
        {item.key}
      </Text>
      {item.discardedAt ? (
        <Alert color="gray" variant="light">
          {t(($) => $.console.signupItem.deletedDescription, {
            date: formatDateTime(item.discardedAt),
          })}
        </Alert>
      ) : null}
      {deleted ? null : <TitleForm item={item} />}
      {!deleted && item.kind === SignupItemKind.OPTIONAL_CONSENT ? (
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
            <Title order={4}>{t(($) => $.console.signupItem.draftTitle)}</Title>
            <DraftEditor item={item} />
          </Stack>
        </Card>
      )}
      <Card withBorder>
        <Stack>
          <Title order={4}>{t(($) => $.console.signupItem.versionsTitle)}</Title>
          <TableRefresh
            queryKey={staffSignupItemsListVersionsOptions({ path: { id: item.id } }).queryKey}
          />
          <VersionHistory itemId={item.id} />
        </Stack>
      </Card>
    </Stack>
  )
}
