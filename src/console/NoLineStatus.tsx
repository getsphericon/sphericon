import { useTranslation } from 'react-i18next'

import { StatusIndicator } from '../components/StatusIndicator.tsx'

// NoLineStatus is the status of a Sign-up item from before items had a line (ADR 0407): a Staff member
// has to write one before sign-up asks it.
export function NoLineStatus() {
  const { t } = useTranslation()
  return (
    <StatusIndicator type="warning" details={[t(($) => $.console.signupItems.noLineDetails)]}>
      {t(($) => $.console.signupItems.noLine)}
    </StatusIndicator>
  )
}
