import { Group, Pill, Scroller } from '@mantine/core'
import { IconFilterOff } from '@tabler/icons-react'
import { useLocation, useNavigate } from '@tanstack/react-router'
import { useTranslation } from 'react-i18next'

import { TableToolbarAction } from './TableRefresh.tsx'

interface TableFilter {
  key: string
  label: string
  onRemove: () => void
}

export function ActiveTableFilters({ filters }: { filters: TableFilter[] }) {
  const { t } = useTranslation()
  if (filters.length === 0) {
    return null
  }
  return (
    <Scroller flex={1} miw={0} controlSize={20}>
      <Group gap={4} wrap="nowrap" w="max-content">
        {filters.map(({ key, label, onRemove }) => (
          <Pill
            key={key}
            withRemoveButton
            onRemove={onRemove}
            removeButtonProps={{
              tabIndex: 0,
              'aria-hidden': false,
              'aria-label': t(($) => $.table.removeFilter, { filter: label }),
            }}
          >
            {label}
          </Pill>
        ))}
      </Group>
    </Scroller>
  )
}

export function ResetFiltersButton({ active, onClear }: { active: boolean; onClear: () => void }) {
  const { t } = useTranslation()
  return (
    <TableToolbarAction
      label={t(($) => $.table.clearFilters)}
      icon={<IconFilterOff size={16} />}
      idleHint={active ? undefined : t(($) => $.table.noFiltersToClear)}
      onClick={onClear}
    />
  )
}

export function RouteFilterReset({
  draft,
  onClearDraft,
}: {
  draft?: string | undefined
  onClearDraft?: (() => void) | undefined
}) {
  const hasQuery = useLocation({ select: (location) => Boolean(location.searchStr) })
  const navigate = useNavigate()
  return (
    <ResetFiltersButton
      active={hasQuery || Boolean(draft)}
      onClear={() => {
        onClearDraft?.()
        void navigate({ to: '.', search: {}, replace: true, viewTransition: false })
      }}
    />
  )
}
