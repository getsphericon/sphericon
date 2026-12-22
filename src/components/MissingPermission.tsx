import { Alert } from '@mantine/core'
import { useTranslation } from 'react-i18next'

// What a dialog opened by its address shows in place of its form to a person who may not create
// there (ADR 0348). `message` names who can give the permission where that is not a Workspace's
// Owner or Admin.
export function MissingPermission({ message }: { message?: string | undefined }) {
  const { t } = useTranslation()
  return <Alert>{message ?? t(($) => $.missingPermission)}</Alert>
}
