import { Alert } from '@mantine/core'
import { useTranslation } from 'react-i18next'

import { testsOpen } from './condition.ts'

export function WeakOpenWarning({ test }: { test: Parameters<typeof testsOpen>[0] }) {
  const { t } = useTranslation()
  return testsOpen(test) ? (
    <Alert color="yellow">{t(($) => $.conditions.weakOpenWarning)}</Alert>
  ) : null
}
