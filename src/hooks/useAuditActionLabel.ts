import { camelCase } from 'es-toolkit'
import { useMemo } from 'react'
import { useTranslation } from 'react-i18next'

import type { AuditAction } from '../generated/site-orval/models.ts'
import type { InstanceAuditAction } from '../generated/staff-orval/models.ts'
import type { AuditAction as StaffAuditAction } from '../generated/staffee-orval/models.ts'
import type { CodeKey } from '../utils/codeKey.ts'

// An action of a Workspace's Audit log or of the Instance audit log, as the contract declares it.
type AnyAuditAction = AuditAction | StaffAuditAction | InstanceAuditAction

type AuditActionKey = CodeKey<AnyAuditAction>

// useAuditActionLabel names the action of an Audit entry by its words: what the actor did. The code
// stays what is stored, filtered on, sent and exported. Every action the contract declares has its
// words under its CodeKey, which the compiler checks; an action it does not declare shows its code.
export function useAuditActionLabel() {
  const { t } = useTranslation()
  return useMemo(() => {
    const words: Record<AuditActionKey, string> = t(($) => $.auditActions, { returnObjects: true })
    const worded = (key: string): key is AuditActionKey => Object.hasOwn(words, key)
    return (action: string): string => {
      const key = camelCase(action)
      return worded(key) ? words[key] : action
    }
  }, [t])
}
