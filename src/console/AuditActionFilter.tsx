import { useNavigate } from '@tanstack/react-router'
import { useTranslation } from 'react-i18next'

import { FilterSelect } from '../components/FilterInputs.tsx'
import { useAuditActionLabel } from '../hooks/useAuditActionLabel.ts'
import { labelledActionFilter } from '../utils/actionFilter.ts'

// The action filter of an audit log, kept in the route's search: a change of it starts again from the
// first page.
export function AuditActionFilter({ actions, value }: { actions: string[]; value: string | null }) {
  const { t } = useTranslation()
  const navigate = useNavigate()
  const labelOf = useAuditActionLabel()
  const label = t(($) => $.console.instance.auditLog.action)
  return (
    <FilterSelect
      size="grid-toolbar"
      filter={labelledActionFilter}
      searchable
      clearable
      aria-label={label}
      placeholder={t(($) => $.settings.auditLog.anyAction)}
      value={value}
      onChange={(next) =>
        void navigate({
          to: '.',
          search: (prev) => ({ ...prev, action: next ?? undefined, page: 1 }),
        })
      }
      data={actions.map((action) => ({ value: action, label: labelOf(action) }))}
    />
  )
}
