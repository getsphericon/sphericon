import { camelCase } from 'es-toolkit'
import { useCallback } from 'react'
import { useTranslation } from 'react-i18next'

import { AuditAction } from '../generated/site-orval/models.ts'
import { InstanceAuditAction } from '../generated/staff-orval/models.ts'
import { AuditAction as StaffAuditAction } from '../generated/staffee-orval/models.ts'
import type { CodeKey } from '../utils/codeKey.ts'

// An action of a Workspace's Audit log or of the Instance audit log, as the contract declares it.
type AnyAuditAction = AuditAction | StaffAuditAction | InstanceAuditAction

type AuditActionKey = CodeKey<AnyAuditAction>

const declaredKeys = new Set<string>(
  [AuditAction, StaffAuditAction, InstanceAuditAction].flatMap((actions) =>
    Object.values(actions).map((action) => camelCase(action)),
  ),
)

const isDeclared = (key: string): key is AuditActionKey => declaredKeys.has(key)

// useAuditActionLabel names the action of an Audit entry by its words: what the actor did. The code
// stays what is stored, filtered on, sent and exported. Every action the contract declares has its
// words under its CodeKey, which the compiler checks; an action it does not declare shows its code.
export function useAuditActionLabel() {
  const { t } = useTranslation()
  return useCallback(
    // Only the one key is read: a label is drawn per row, and `returnObjects` translates them all.
    (action: string): string => {
      const key = camelCase(action)
      return isDeclared(key) ? t(($) => $.auditActions[key]) : action
    },
    [t],
  )
}
