import {
  ActionBar,
  Box,
  Button,
  Group,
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
import { refusedBy } from '../../forms/refusals.ts'
import type { Refused } from '../../forms/refusals.ts'
import { SaveForm } from '../../forms/SaveForm.tsx'
import { useAppForm } from '../../forms/useAppForm.ts'
import { ApplyTagInput as zApplyTagInput } from '../../generated/site-orval/forms.ts'
import type {
  SiteContactCsvExportsCreateParams,
  SiteContactListItem,
} from '../../generated/site-orval/models.ts'
import {
  getSiteTagsListQueryOptions,
  useSiteTagApplicationsCreate,
  useSiteTagRemovalsCreate,
} from '../../generated/site-orval/site-tags/site-tags.ts'
import { useMutationFeedback } from '../../hooks/useMutationFeedback.ts'
import { tagSuggestionsParams } from '../../utils/listParams.ts'
import { can } from '../../utils/permissions.ts'
import { workspaceOptions } from '../../utils/workspace.ts'
import { EraseContactsModal } from './ContactErasures.tsx'
import type { ErasureOf } from './ContactErasures.tsx'

// The Contacts ticked on the page, which the Tag actions are sent for.
interface SelectionProps {
  workspaceId: string
  contacts: SiteContactListItem[]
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
        {/* The Tag actions take the page's rows only. */}
        {selectAll && (canExport || canErase) ? (
          <Button variant="subtle" size="compact-sm" onClick={selectAll.select}>
            {t(($) => $.contacts.selection.selectAll, { n: selectAll.total })}
          </Button>
        ) : null}
        <ActionBar.Divider />
        {allCount === undefined ? (
          <>
            <AddTag workspaceId={workspaceId} contacts={contacts} untick={untick} />
            <RemoveTag workspaceId={workspaceId} contacts={contacts} untick={untick} />
          </>
        ) : (
          <>
            <UnavailableAction
              icon={IconTag}
              label={t(($) => $.contacts.selection.addTag)}
              reason={t(($) => $.contacts.selection.pageOnly)}
            />
            <UnavailableAction
              icon={IconTagOff}
              label={t(($) => $.contacts.selection.removeTag)}
              reason={t(($) => $.contacts.selection.pageOnly)}
            />
          </>
        )}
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
function AddTagForm({ workspaceId, contacts, untick }: SelectionProps) {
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
  async function addTag(value: z.input<typeof zApplyTagInput>) {
    await addMutation.mutateAsync({
      workspaceId,
      data: { ...value, contactIds: contacts.map(({ id }) => id) },
    })
  }
  return (
    <SaveForm form={form} pending={addMutation.isPending}>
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
                <Button type="submit" loading={addMutation.isPending}>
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
function RemoveTag({ workspaceId, contacts, untick }: SelectionProps) {
  const { t } = useTranslation()
  const actionFeedback = useMutationFeedback()
  const removeMutation = useSiteTagRemovalsCreate({
    mutation: {
      onSuccess: (_, { data }) => {
        actionFeedback.success(t(($) => $.contacts.selection.tagRemoved))
        untick(data.contactIds)
      },
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.contacts.selection.removeTagError),
        ),
    },
  })
  const having = countBy(
    contacts.flatMap((contact) => contact.tags),
    (tag) => tag,
  )
  const carried = Object.entries(having).toSorted(([a], [b]) => a.localeCompare(b))
  if (carried.length === 0) {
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
          loading={removeMutation.isPending}
        >
          {t(($) => $.contacts.selection.removeTag)}
        </Button>
      </Menu.Target>
      <Menu.Dropdown>
        <ScrollArea.Autosize mah={320}>
          {carried.map(([name, count]) => (
            <Menu.Item
              key={name}
              rightSection={
                <Text size="xs" c="dimmed">
                  {t(($) => $.contacts.selection.having, {
                    having: count,
                    total: contacts.length,
                  })}
                </Text>
              }
              onClick={() =>
                removeMutation.mutate({
                  workspaceId,
                  data: { name, contactIds: contacts.map(({ id }) => id) },
                })
              }
            >
              {name}
            </Menu.Item>
          ))}
        </ScrollArea.Autosize>
      </Menu.Dropdown>
    </Menu>
  )
}
