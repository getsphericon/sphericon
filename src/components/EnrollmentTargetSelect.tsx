import { Combobox, InputBase, Stack, Text, useCombobox } from '@mantine/core'
import { useDebouncedValue } from '@mantine/hooks'
import { useInfiniteQuery, useQuery } from '@tanstack/react-query'
import type { TFunction } from 'i18next'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'

import type { EnrollmentTargetUnavailableReason } from '../generated/site-orval/models.ts'
import {
  getSiteAutomationEnrollmentTargetsGetQueryOptions,
  getSiteAutomationEnrollmentTargetsListInfiniteQueryOptions,
} from '../generated/site-orval/site-automations/site-automations.ts'
import { hasErrorStatus } from '../utils/apiErrors.ts'
import { nextPageParam } from '../utils/serverPage.ts'

interface EnrollmentTargetSelectProps {
  workspaceId: string
  sourceAutomationId?: string
  value: string
  onChange: (value: string) => void
  label: string
  description?: string
  error: string | undefined
}

const MORE = 'load-more'
const RETRY = 'retry'

function savedTargetMessage(
  t: TFunction,
  reason: EnrollmentTargetUnavailableReason | null | undefined,
  isStep: boolean,
): string | null {
  switch (reason) {
    case 'self':
      return t(($) => $.automations.enrollmentTarget.self)
    case 'archived':
      return isStep
        ? t(($) => $.automations.enrollmentTarget.archived)
        : t(($) => $.automations.enrollmentTarget.archivedRule)
    case 'dateTrigger':
      return t(($) => $.automations.enrollmentTarget.dateTrigger)
    case null:
    case undefined:
      break
  }
  return null
}

export function EnrollmentTargetSelect({
  workspaceId,
  sourceAutomationId,
  value,
  onChange,
  label,
  description,
  error,
}: EnrollmentTargetSelectProps) {
  const { t } = useTranslation()
  const [search, setSearch] = useState<string | null>(null)
  const [chosen, setChosen] = useState<{ id: string; name: string }>()
  const combobox = useCombobox({
    onDropdownClose: () => {
      setSearch(null)
      combobox.resetSelectedOption()
    },
  })
  const source = sourceAutomationId ? { sourceAutomationId } : {}
  // Typing is searched once it pauses; closing the list drops the search at once.
  const [debounced] = useDebouncedValue(search, 250)
  const term = search === null ? undefined : debounced?.trim()
  const waiting = search !== null && search !== debounced
  const selected = useQuery({
    ...getSiteAutomationEnrollmentTargetsGetQueryOptions(workspaceId, value, source),
    enabled: value !== '',
    retry: false,
  })
  const suggestions = useInfiniteQuery({
    ...getSiteAutomationEnrollmentTargetsListInfiniteQueryOptions(workspaceId, {
      ...source,
      ...(term ? { search: term } : {}),
    }),
    enabled: combobox.dropdownOpened,
    initialPageParam: 1,
    getNextPageParam: nextPageParam,
    retry: false,
  })
  // An exact read can revoke a label that is still in a cached suggestions page.
  const missing = hasErrorStatus(selected.error, [401, 403, 404, 410])
  const options = waiting
    ? []
    : (suggestions.data?.pages.flatMap((page) =>
        page.items.filter((item) => !missing || item.id !== value),
      ) ?? [])
  const selectedLabel = missing
    ? ''
    : (selected.data?.name ?? (chosen?.id === value ? chosen.name : ''))
  let savedStatus: string | null
  if (missing) {
    savedStatus = t(($) => $.automations.enrollmentTarget.missing)
  } else if (selected.isError) {
    savedStatus = t(($) => $.automations.enrollmentTarget.readFailed)
  } else if (selected.isLoading) {
    savedStatus = t(($) => $.automations.enrollmentTarget.loading)
  } else {
    savedStatus = savedTargetMessage(
      t,
      selected.data?.unavailableReason,
      sourceAutomationId !== undefined,
    )
  }

  function renderSuggestionStatus() {
    if (waiting || suggestions.isFetching) {
      return <Combobox.Empty>{t(($) => $.automations.enrollmentTarget.loading)}</Combobox.Empty>
    }
    if (suggestions.isError && !suggestions.isFetchNextPageError) {
      return (
        <Combobox.Option value={RETRY}>
          {t(($) => $.automations.enrollmentTarget.retry)}
        </Combobox.Option>
      )
    }
    if (options.length === 0) {
      return <Combobox.Empty>{t(($) => $.automations.enrollmentTarget.empty)}</Combobox.Empty>
    }
    if (suggestions.hasNextPage) {
      return (
        <Combobox.Option value={MORE}>
          {suggestions.isFetchNextPageError
            ? t(($) => $.automations.enrollmentTarget.retry)
            : t(($) => $.automations.enrollmentTarget.more)}
        </Combobox.Option>
      )
    }
    return null
  }

  return (
    <Stack gap="xs">
      <Combobox
        store={combobox}
        onOptionSubmit={(id) => {
          if (id === MORE) {
            void suggestions.fetchNextPage()
            return
          }
          if (id === RETRY) {
            void suggestions.refetch()
            return
          }
          const target = options.find((option) => option.id === id)
          if (target) {
            setChosen(target)
            onChange(target.id)
            combobox.closeDropdown()
          }
        }}
      >
        <Combobox.Target targetType="input" withExpandedAttribute>
          <InputBase
            label={label}
            description={description}
            error={error}
            rightSection={<Combobox.Chevron />}
            rightSectionPointerEvents="none"
            value={search ?? selectedLabel}
            onClick={() => combobox.openDropdown()}
            onChange={(event) => {
              setSearch(event.currentTarget.value)
              combobox.resetSelectedOption()
              combobox.openDropdown()
            }}
            onBlur={() => combobox.closeDropdown()}
          />
        </Combobox.Target>
        <Combobox.Dropdown>
          <Combobox.Options>
            {options.map((option) => (
              <Combobox.Option key={option.id} value={option.id} active={option.id === value}>
                {option.name}
              </Combobox.Option>
            ))}
            {renderSuggestionStatus()}
          </Combobox.Options>
        </Combobox.Dropdown>
      </Combobox>
      {savedStatus ? <Text size="sm">{savedStatus}</Text> : null}
    </Stack>
  )
}
