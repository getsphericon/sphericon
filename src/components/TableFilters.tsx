import { ActionIcon, Group, Pill, Scroller, Tooltip } from '@mantine/core'
import { IconFilterOff } from '@tabler/icons-react'
import { useLocation, useNavigate } from '@tanstack/react-router'
import { useTranslation } from 'react-i18next'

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
  const label = t(($) => $.table.clearFilters)
  return (
    <Tooltip
      withArrow
      label={active ? label : t(($) => $.table.noFiltersToClear)}
      events={{ hover: true, focus: true, touch: false }}
    >
      {/* Inactive, it fades rather than takes the disabled fill, so it sits level with the other
          icons of the toolbar. */}
      <ActionIcon
        variant="subtle"
        color="gray"
        aria-label={label}
        aria-disabled={!active}
        opacity={active ? 1 : 0.4}
        onClick={active ? onClear : undefined}
      >
        <IconFilterOff size={16} />
      </ActionIcon>
    </Tooltip>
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
