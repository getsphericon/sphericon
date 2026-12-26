import {
  ActionBar,
  Box,
  Button,
  Group,
  Loader,
  Menu,
  Popover,
  ScrollArea,
  Text,
  Tooltip,
} from '@mantine/core'
import { useDisclosure } from '@mantine/hooks'
import { IconDownload, IconTag, IconTagOff, IconTrash } from '@tabler/icons-react'
import { useQuery } from '@tanstack/react-query'
import { countBy } from 'es-toolkit'
import { useState } from 'react'
import type { ComponentProps } from 'react'
import { useTranslation } from 'react-i18next'
import type * as z from 'zod'

import { ContactCsvExportModal } from '../../components/ContactCsvExportModal.tsx'
import { Icon } from '../../components/Icon.tsx'
import type { Selected } from '../../components/PagedTable.tsx'
import { QueryBoundary } from '../../components/QueryBoundary.tsx'
import { refusedBy } from '../../forms/refusals.ts'
import type { Refused } from '../../forms/refusals.ts'
import { SaveForm } from '../../forms/SaveForm.tsx'
import { useAppForm } from '../../forms/useAppForm.ts'
import {
  ApplyTagInput as zApplyTagInput,
  siteContactTagCountsListQueryPageSizeMax,
} from '../../generated/site-orval/forms.ts'
import type {
  SiteContactCsvExportsCreateParams,
  SiteContactListItem,
  SiteBulkTagApplicationsCreateParams,
  SiteContactTagCount,
} from '../../generated/site-orval/models.ts'
import {
  getSiteTagsListQueryOptions,
  useSiteBulkTagApplicationsCreate,
  useSiteBulkTagRemovalsCreate,
  useSiteContactTagCountsListSuspense,
  useSiteTagApplicationsCreate,
  useSiteTagRemovalsCreate,
} from '../../generated/site-orval/site-tags/site-tags.ts'
import { useConfirmation } from '../../hooks/useConfirmation.tsx'
import { useMutationFeedback } from '../../hooks/useMutationFeedback.ts'
import { tagSuggestionsParams } from '../../utils/listParams.ts'
import { can } from '../../utils/permissions.ts'
import { workspaceOptions } from '../../utils/workspace.ts'
import { EraseContactsModal } from './ContactErasures.tsx'
import type { ErasureOf } from './ContactErasures.tsx'

// What a Tag action is sent for: the Contacts ticked on the page, or `all` the list's filter matches,
// which change in the background.
interface SelectionProps {
  workspaceId: string
  contacts: SiteContactListItem[]
  all: { filter: SiteBulkTagApplicationsCreateParams; count: number } | undefined
  untick: (ids: string[]) => void
}

type ExportOf = Pick<ComponentProps<typeof ContactCsvExportModal>, 'contactIds' | 'filter'>

// ContactSelectionBar is the actions on the Contacts ticked in the list, or on everything its
// `filter` matches once the selection is extended to it. An action that succeeded unticks the
// Contacts it was sent for; a refused one keeps them.
export function ContactSelectionBar({
  workspaceId,
  selected,
  filter,
  onErasureStarted,
}: {
  workspaceId: string
  selected: Selected<SiteContactListItem>
  filter: SiteContactCsvExportsCreateParams
  onErasureStarted: (erasureId: string) => void
}) {
  const { t } = useTranslation()
  const { data: workspace } = useQuery(workspaceOptions(workspaceId))
  const canExport = can(workspace, 'contacts:export')
  const canErase = can(workspace, 'contacts:erase')
  // What a modal is of, fixed as it opens: a refresh of the list or the end of the selection changes
  // nothing in an open modal, which stands beside the bar so it outlives it.
  const [exported, setExported] = useState<ExportOf>({ contactIds: [] })
  const [exportOpened, { open: openExport, close: closeExport }] = useDisclosure(false)
  const [erasing, setErasing] = useState<ErasureOf>({ contactIds: [], count: 0 })
  const [eraseOpened, { open: openErase, close: closeErase }] = useDisclosure(false)
  const { records: contacts, allCount, selectAll, untick } = selected
  const ids = contacts.map(({ id }) => id)
  const picked = allCount === undefined ? { contactIds: ids } : { filter }
  const n = allCount ?? contacts.length
  const tagged = {
    workspaceId,
    contacts,
    all: allCount === undefined ? undefined : { filter, count: allCount },
    untick,
  }
  const count = t(($) => $.contacts.selection.count, { n })
  return (
    <>
      <ActionBar
        opened={contacts.length > 0}
        onClose={() => untick(ids)}
        shadow="md"
        aria-label={t(($) => $.contacts.selection.label)}
        announcement={count}
      >
        <Text size="sm">{count}</Text>
        {selectAll ? (
          <Button variant="subtle" size="compact-sm" onClick={selectAll.select}>
            {t(($) => $.contacts.selection.selectAll, { n: selectAll.total })}
          </Button>
        ) : null}
        <ActionBar.Divider />
        <AddTag {...tagged} />
        <RemoveTag {...tagged} />
        {canExport ? (
          <Button
            variant="default"
            size="compact-sm"
            leftSection={<Icon icon={IconDownload} />}
            onClick={() => {
              setExported(picked)
              openExport()
            }}
          >
            {t(($) => $.contactCsvExport.action)}
          </Button>
        ) : null}
        {canErase ? (
          <Button
            variant="default"
            size="compact-sm"
            leftSection={<Icon icon={IconTrash} />}
            onClick={() => {
              setErasing({ ...picked, count: n })
              openErase()
            }}
          >
            {t(($) => $.contacts.erase)}
          </Button>
        ) : null}
        <ActionBar.CloseButton />
      </ActionBar>
      <ContactCsvExportModal
        workspaceId={workspaceId}
        {...exported}
        opened={exportOpened}
        onClose={closeExport}
        onExported={() => untick(exported.contactIds ?? ids)}
      />
      <EraseContactsModal
        workspaceId={workspaceId}
        of={erasing}
        opened={eraseOpened}
        onClose={closeErase}
        onStarted={(erasureId) => {
          untick(erasing.contactIds ?? ids)
          onErasureStarted(erasureId)
        }}
      />
    </>
  )
}

// An action of the bar with nothing to act on yet: it looks disabled and says when it is available,
// on hover and focus (docs/standards/ui.md, "Disabled actions").
function UnavailableAction({
  icon,
  label,
  reason,
}: {
  icon: ComponentProps<typeof Icon>['icon']
  label: string
  reason: string
}) {
  return (
    <Tooltip label={reason} events={{ hover: true, focus: true, touch: true }}>
      <Button
        variant="default"
        size="compact-sm"
        leftSection={<Icon icon={icon} />}
        data-disabled
        aria-disabled
        onClick={(event) => event.preventDefault()}
      >
        {label}
      </Button>
    </Tooltip>
  )
}

function AddTag(props: SelectionProps) {
  const { t } = useTranslation()
  const [opened, setOpened] = useState(false)
  return (
    <Popover opened={opened} onChange={setOpened} position="top" width={320} trapFocus>
      <Popover.Target>
        <Button
          variant="default"
          size="compact-sm"
          leftSection={<Icon icon={IconTag} />}
          onClick={() => setOpened((was) => !was)}
        >
          {t(($) => $.contacts.selection.addTag)}
        </Button>
      </Popover.Target>
      <Popover.Dropdown>
        <AddTagForm {...props} />
      </Popover.Dropdown>
    </Popover>
  )
}

// The name of the Tag to add: one of the Workspace's, or a new one, created on first use.
function AddTagForm({ workspaceId, contacts, all, untick }: SelectionProps) {
  const { t } = useTranslation()
  const actionFeedback = useMutationFeedback()
  const tags = useQuery(getSiteTagsListQueryOptions(workspaceId, tagSuggestionsParams()))
  const start: z.input<typeof zApplyTagInput> = { name: '' }
  const form = useAppForm({
    defaultValues: start,
    validators: {
      onDynamic: zApplyTagInput,
      onSubmitAsync: async ({ value, formApi }): Promise<Refused> =>
        refusedBy(formApi, addTag(value)),
    },
  })
  const addMutation = useSiteTagApplicationsCreate({
    mutation: {
      onSuccess: (_, { data }) => {
        actionFeedback.success(t(($) => $.contacts.selection.tagAdded))
        untick(data.contactIds)
      },
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.contacts.selection.addTagError),
          form,
        ),
    },
  })
  const addToAll = useSiteBulkTagApplicationsCreate({
    mutation: {
      onMutate: () => contacts.map(({ id }) => id),
      onSuccess: ({ count }, _, ids) => {
        actionFeedback.success(
          count > 0
            ? t(($) => $.contacts.selection.tagAdding, { count })
            : t(($) => $.contacts.selection.noneLeft),
        )
        untick(ids)
      },
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.contacts.selection.addTagError),
          form,
        ),
    },
  })
  const pending = addMutation.isPending || addToAll.isPending
  async function addTag(value: z.input<typeof zApplyTagInput>) {
    if (all) {
      await addToAll.mutateAsync({ workspaceId, params: all.filter, data: value })
      return
    }
    await addMutation.mutateAsync({
      workspaceId,
      data: { ...value, contactIds: contacts.map(({ id }) => id) },
    })
  }
  return (
    <SaveForm form={form} pending={pending}>
      {all ? (
        <Text size="sm">{t(($) => $.contacts.selection.addTagToAll, { count: all.count })}</Text>
      ) : null}
      <form.AppField name="name">
        {(field) => (
          <field.AutocompleteField
            label={t(($) => $.contacts.selection.tag)}
            data={(tags.data?.items ?? []).map((tag) => tag.name)}
            // Inside the popover, which a click outside it closes.
            comboboxProps={{ withinPortal: false }}
            inputContainer={(input) => (
              <Group gap="xs" wrap="nowrap">
                <Box flex={1}>{input}</Box>
                <Button type="submit" loading={pending}>
                  {t(($) => $.contacts.selection.add)}
                </Button>
              </Group>
            )}
          />
        )}
      </form.AppField>
    </SaveForm>
  )
}

// The Tags the selected Contacts carry, each with how many of them have it.
function RemoveTag({ workspaceId, contacts, all, untick }: SelectionProps) {
  const { t } = useTranslation()
  const confirm = useConfirmation()
  const actionFeedback = useMutationFeedback()
  const onError = (error: Error) =>
    actionFeedback.error(
      error,
      t(($) => $.contacts.selection.removeTagError),
    )
  const removeMutation = useSiteTagRemovalsCreate({
    mutation: {
      onSuccess: (_, { data }) => {
        actionFeedback.success(t(($) => $.contacts.selection.tagRemoved))
        untick(data.contactIds)
      },
      onError,
    },
  })
  const removeFromAll = useSiteBulkTagRemovalsCreate({
    mutation: {
      onMutate: () => contacts.map(({ id }) => id),
      onSuccess: ({ count }, _, ids) => {
        actionFeedback.success(
          count > 0
            ? t(($) => $.contacts.selection.tagRemoving, { count })
            : t(($) => $.contacts.selection.noneHaveTag),
        )
        untick(ids)
      },
      onError,
    },
  })
  const having = countBy(
    contacts.flatMap((contact) => contact.tags),
    (tag) => tag,
  )
  const carried = Object.entries(having)
    .map(([name, count]) => ({ name, count }))
    .toSorted((a, b) => a.name.localeCompare(b.name))
  if (!all && carried.length === 0) {
    return (
      <UnavailableAction
        icon={IconTagOff}
        label={t(($) => $.contacts.selection.removeTag)}
        reason={t(($) => $.contacts.selection.noTags)}
      />
    )
  }
  return (
    <Menu position="top">
      <Menu.Target>
        <Button
          variant="default"
          size="compact-sm"
          leftSection={<Icon icon={IconTagOff} />}
          loading={removeMutation.isPending || removeFromAll.isPending}
        >
          {t(($) => $.contacts.selection.removeTag)}
        </Button>
      </Menu.Target>
      <Menu.Dropdown>
        <ScrollArea.Autosize mah={320}>
          {all ? (
            <QueryBoundary
              fallback={<Loader size="sm" />}
              errorTitle={t(($) => $.contacts.selection.tagsError)}
            >
              <TagsOfAll
                workspaceId={workspaceId}
                all={all}
                onPick={({ name, count }) =>
                  confirm({
                    title: t(($) => $.contacts.selection.removeTag),
                    name,
                    description: t(($) => $.contacts.selection.removeFromAll, { count }),
                    confirmLabel: t(($) => $.contacts.selection.removeTag),
                    onConfirm: () =>
                      removeFromAll.mutate({ workspaceId, params: all.filter, data: { name } }),
                  })
                }
              />
            </QueryBoundary>
          ) : (
            <TagItems
              tags={carried}
              total={contacts.length}
              onPick={({ name }) =>
                removeMutation.mutate({
                  workspaceId,
                  data: { name, contactIds: contacts.map(({ id }) => id) },
                })
              }
            />
          )}
        </ScrollArea.Autosize>
      </Menu.Dropdown>
    </Menu>
  )
}

// The Tags of everything the filter matches, the most carried first. The hundred of one page are
// enough: a filter by a Tag brings a rarer one up, as the last line says.
function TagsOfAll({
  workspaceId,
  all,
  onPick,
}: {
  workspaceId: string
  all: NonNullable<SelectionProps['all']>
  onPick: (tag: SiteContactTagCount) => void
}) {
  const { t } = useTranslation()
  const { data } = useSiteContactTagCountsListSuspense(workspaceId, {
    ...all.filter,
    pageSize: siteContactTagCountsListQueryPageSizeMax,
  })
  const shown = data.items.length
  if (shown === 0) {
    return <Menu.Label>{t(($) => $.contacts.selection.noneTagged)}</Menu.Label>
  }
  return (
    <>
      <TagItems tags={data.items} total={all.count} onPick={onPick} />
      {data.totalItems > shown ? (
        <Menu.Label>{t(($) => $.contacts.selection.moreTags, { shown })}</Menu.Label>
      ) : null}
    </>
  )
}

function TagItems({
  tags,
  total,
  onPick,
}: {
  tags: SiteContactTagCount[]
  total: number
  onPick: (tag: SiteContactTagCount) => void
}) {
  const { t } = useTranslation()
  return tags.map((tag) => (
    <Menu.Item
      key={tag.name}
      rightSection={
        <Text size="xs" c="dimmed">
          {t(($) => $.contacts.selection.having, { having: tag.count, total })}
        </Text>
      }
      onClick={() => onPick(tag)}
    >
      {tag.name}
    </Menu.Item>
  ))
}
