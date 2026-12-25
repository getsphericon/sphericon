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
import { IconTag, IconTagOff } from '@tabler/icons-react'
import { useQuery } from '@tanstack/react-query'
import { countBy } from 'es-toolkit'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import type * as z from 'zod'

import { Icon } from '../../components/Icon.tsx'
import { refusedBy } from '../../forms/refusals.ts'
import type { Refused } from '../../forms/refusals.ts'
import { SaveForm } from '../../forms/SaveForm.tsx'
import { useAppForm } from '../../forms/useAppForm.ts'
import { ApplyTagInput as zApplyTagInput } from '../../generated/site-orval/forms.ts'
import type { SiteContactListItem } from '../../generated/site-orval/models.ts'
import {
  getSiteTagsListQueryOptions,
  useSiteTagApplicationsCreate,
  useSiteTagRemovalsCreate,
} from '../../generated/site-orval/site-tags/site-tags.ts'
import { useMutationFeedback } from '../../hooks/useMutationFeedback.ts'
import { tagSuggestionsParams } from '../../utils/listParams.ts'

interface SelectionProps {
  workspaceId: string
  contacts: SiteContactListItem[]
  untick: (ids: string[]) => void
}

// ContactSelectionBar is the actions on the Contacts ticked in the list. An action that succeeded
// unticks the Contacts it was sent for; a refused one keeps them.
export function ContactSelectionBar({ workspaceId, contacts, untick }: SelectionProps) {
  const { t } = useTranslation()
  const count = t(($) => $.contacts.selection.count, { n: contacts.length })
  return (
    <ActionBar
      opened={contacts.length > 0}
      onClose={() => untick(contacts.map(({ id }) => id))}
      shadow="md"
      aria-label={t(($) => $.contacts.selection.label)}
      announcement={count}
    >
      <Text size="sm">{count}</Text>
      <ActionBar.Divider />
      <AddTag workspaceId={workspaceId} contacts={contacts} untick={untick} />
      <RemoveTag workspaceId={workspaceId} contacts={contacts} untick={untick} />
      <ActionBar.CloseButton />
    </ActionBar>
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
  // Nothing to remove: the button looks disabled and says when it is available, on hover and focus
  // (docs/standards/ui.md, "Disabled actions").
  if (carried.length === 0) {
    return (
      <Tooltip
        label={t(($) => $.contacts.selection.noTags)}
        events={{ hover: true, focus: true, touch: true }}
      >
        <Button
          variant="default"
          size="compact-sm"
          leftSection={<Icon icon={IconTagOff} />}
          data-disabled
          aria-disabled
          onClick={(event) => event.preventDefault()}
        >
          {t(($) => $.contacts.selection.removeTag)}
        </Button>
      </Tooltip>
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
