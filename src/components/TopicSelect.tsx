import { Combobox, InputBase, ScrollArea, Stack, useCombobox } from '@mantine/core'
import type { ElementProps, InputBaseProps } from '@mantine/core'
import { useDebouncedValue } from '@mantine/hooks'
import { uniq } from 'es-toolkit'
import type { TFunction } from 'i18next'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'

import type { SiteTopicChoice } from '../generated/site-orval/models.ts'
import {
  useSiteTopicChoicesList,
  useSiteTopicsGet,
} from '../generated/site-orval/site-topics/site-topics.ts'
import { hasErrorStatus } from '../utils/apiErrors.ts'

interface TopicSelectProps extends Omit<
  InputBaseProps & ElementProps<'input', keyof InputBaseProps>,
  'value' | 'onChange'
> {
  workspaceId: string
  value: string | null
  onChange: (choice: SiteTopicChoice | null) => void
  includeArchived?: boolean
  excludedIds?: readonly string[]
  clearable?: boolean
}

const NEXT = 'next-page'
const PREVIOUS = 'previous-page'
const RETRY = 'retry'

interface ChoicesProps {
  items: SiteTopicChoice[]
  page: number
  totalPages: number
  isError: boolean
  isFetching: boolean
  value: string | null
}

function choiceLabel(t: TFunction, choice: SiteTopicChoice) {
  return choice.archived
    ? t(($) => $.conditions.archivedSender, { name: choice.name })
    : choice.name
}

function ChoiceOptions({ items, page, totalPages, isError, isFetching, value }: ChoicesProps) {
  const { t } = useTranslation()
  let notice
  if (isError) {
    notice = <Combobox.Option value={RETRY}>{t(($) => $.topics.choices.retry)}</Combobox.Option>
  } else if (isFetching) {
    notice = <Combobox.Empty>{t(($) => $.topics.choices.loading)}</Combobox.Empty>
  } else if (items.length === 0) {
    notice = <Combobox.Empty>{t(($) => $.topics.choices.empty)}</Combobox.Empty>
  }
  return (
    <Combobox.Options aria-label={t(($) => $.topics.choices.label)}>
      <ScrollArea.Autosize mah={280} type="auto">
        {items.map((item) => (
          <Combobox.Option key={item.id} value={item.id} active={item.id === value}>
            {choiceLabel(t, item)}
          </Combobox.Option>
        ))}
        {notice}
        {page > 1 && !isFetching && (
          <Combobox.Option value={PREVIOUS}>{t(($) => $.topics.choices.previous)}</Combobox.Option>
        )}
        {page < totalPages && !isFetching && (
          <Combobox.Option value={NEXT}>{t(($) => $.topics.choices.next)}</Combobox.Option>
        )}
      </ScrollArea.Autosize>
    </Combobox.Options>
  )
}

interface SelectionState {
  saved: ReturnType<typeof useSiteTopicsGet>
  selected: SiteTopicChoice | null
  missing: boolean
  includeArchived: boolean
}

function savedStatus(t: TFunction, { saved, selected, missing, includeArchived }: SelectionState) {
  if (missing) {
    return t(($) => $.topics.choices.missing)
  }
  if (saved.isError) {
    return t(($) => $.topics.choices.lookupFailed)
  }
  if (selected?.archived && !includeArchived) {
    return t(($) => $.topics.choices.archived)
  }
  if (saved.isLoading && selected === null) {
    return t(($) => $.topics.choices.loading)
  }
  return undefined
}

interface ChoiceQuery {
  search: string | null
  page: number
  includeArchived: boolean
  excludeTopic: string[]
}

function useChoices(
  workspaceId: string,
  { search, page, includeArchived, excludeTopic }: ChoiceQuery,
  enabled: boolean,
) {
  const term = search?.trim()
  return useSiteTopicChoicesList(
    workspaceId,
    {
      ...(term ? { search: term } : {}),
      ...(includeArchived ? { includeArchived } : {}),
      ...(page > 1 ? { page } : {}),
      ...(excludeTopic.length > 0 ? { excludeTopic } : {}),
    },
    { query: { enabled, retry: false } },
  )
}

function useSavedTopic(workspaceId: string, value: string | null, includeArchived: boolean) {
  const { t } = useTranslation()
  const [chosen, setChosen] = useState<{ workspace: string; topic: SiteTopicChoice } | null>(null)
  const saved = useSiteTopicsGet(workspaceId, value ?? '', {
    query: { enabled: Boolean(value), retry: false },
  })
  const missing = hasErrorStatus(saved.error, [401, 403, 404, 410])
  const picked =
    chosen?.workspace === workspaceId && chosen.topic.id === value ? chosen.topic : null
  const selected = missing ? null : (saved.data ?? picked)
  const status = savedStatus(t, { saved, selected, missing, includeArchived })
  const unavailable = missing || (selected?.archived && !includeArchived)
  return {
    selected,
    status,
    unavailableId: unavailable ? value : null,
    choose: (topic: SiteTopicChoice) => setChosen({ workspace: workspaceId, topic }),
  }
}

const NONE: readonly string[] = []

// The search results and the saved selection answer different questions. Changing
// search or paging never changes the field value or relies on a page for its label.
export function TopicSelect({
  workspaceId,
  value,
  onChange,
  includeArchived = false,
  excludedIds = NONE,
  clearable,
  description,
  disabled,
  ...props
}: TopicSelectProps) {
  const { t } = useTranslation()
  const [search, setSearch] = useState<string | null>(null)
  const [page, setPage] = useState(1)
  const store = useCombobox({
    onDropdownClose: () => {
      setSearch(null)
      setPage(1)
      store.resetSelectedOption()
    },
  })
  const saved = useSavedTopic(workspaceId, value, includeArchived)
  const excludeTopic = uniq(
    saved.unavailableId ? [...excludedIds, saved.unavailableId] : excludedIds,
  ).toSorted()
  // Typing is searched once it pauses; closing the list drops the search at once.
  const [debounced] = useDebouncedValue(search, 250)
  const term = search === null ? null : debounced
  const waiting = search !== term
  const choices = useChoices(
    workspaceId,
    { search: term, page, includeArchived, excludeTopic },
    store.dropdownOpened && !disabled,
  )
  const options = waiting ? [] : (choices.data?.items ?? [])
  const canClear = Boolean(clearable && value && !disabled)

  function choose(id: string) {
    if (id === NEXT || id === PREVIOUS) {
      setPage(page + (id === NEXT ? 1 : -1))
      store.resetSelectedOption()
      return
    }
    if (id === RETRY) {
      void choices.refetch()
      return
    }
    const topic = options.find((option) => option.id === id)
    if (topic) {
      saved.choose(topic)
      onChange(topic)
      store.closeDropdown()
    }
  }

  return (
    <Combobox store={store} onOptionSubmit={choose}>
      <Combobox.Target targetType="input" withExpandedAttribute>
        <InputBase
          {...props}
          description={
            saved.status ? (
              <Stack gap={4}>
                {description}
                {saved.status}
              </Stack>
            ) : (
              description
            )
          }
          disabled={disabled}
          rightSection={
            canClear ? (
              <Combobox.ClearButton
                aria-label={t(($) => $.topics.choices.clear)}
                onClear={() => {
                  onChange(null)
                  store.closeDropdown()
                }}
              />
            ) : (
              <Combobox.Chevron />
            )
          }
          rightSectionPointerEvents={canClear ? 'auto' : 'none'}
          value={search ?? (saved.selected ? choiceLabel(t, saved.selected) : '')}
          onClick={() => store.openDropdown()}
          onChange={(event) => {
            setSearch(event.currentTarget.value)
            setPage(1)
            store.resetSelectedOption()
            store.openDropdown()
          }}
          onBlur={() => store.closeDropdown()}
        />
      </Combobox.Target>
      <Combobox.Dropdown>
        <ChoiceOptions
          items={options}
          page={page}
          totalPages={choices.data?.totalPages ?? 0}
          isError={choices.isError}
          isFetching={waiting || choices.isFetching}
          value={value}
        />
      </Combobox.Dropdown>
    </Combobox>
  )
}
