import { camelCase } from 'es-toolkit'
import { useTranslation } from 'react-i18next'

import type { StaffPermission } from '../generated/staff-orval/models.ts'
import type { CodeKey } from '../utils/codeKey.ts'

export function useStaffPermissionLabel() {
  const { t } = useTranslation()
  const labels: Record<CodeKey<StaffPermission>, string> = t(($) => $.console.permissions, {
    returnObjects: true,
  })
  return (permission: StaffPermission) => {
    const key = camelCase(permission)
    const known = (value: string): value is CodeKey<StaffPermission> => Object.hasOwn(labels, value)
    return known(key) ? labels[key] : permission
  }
}
