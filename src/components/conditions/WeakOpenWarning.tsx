import { useTranslation } from 'react-i18next'

import { InlineHint } from '../InlineHint.tsx'
import { testsOpen } from './condition.ts'

// WeakOpenWarning notes, by the choice of an open, that it is a weak signal: a note about one
// control, so an InlineHint (docs/standards/ui.md).
export function WeakOpenWarning({ test }: { test: Parameters<typeof testsOpen>[0] }) {
  const { t } = useTranslation()
  return testsOpen(test) ? <InlineHint>{t(($) => $.conditions.weakOpenWarning)}</InlineHint> : null
}
