import { Modal } from '@mantine/core'
import { useState } from 'react'
import type { ReactNode } from 'react'
import { useTranslation } from 'react-i18next'

import { OneTimeSecret } from '../../../components/OneTimeSecret.tsx'
import type {
  SiteEventSourceKeyResponse,
  SiteEventSourceResource,
} from '../../../generated/site-orval/models.ts'
import { ShowIssuedKeyProvider } from './useShowIssuedKey.ts'

// The one dialog of every Key issued on a platform's page: from a row, from the dialog of an input
// or of a new one. The Key is in this state only, and is shown while it is still its input's current
// one, so it goes when the input is archived or its access revoked, wherever that was done.
export function IssuedInputKeyProvider({
  inputs,
  canManage,
  children,
}: {
  inputs: SiteEventSourceResource[]
  canManage: boolean
  children: ReactNode
}) {
  const { t } = useTranslation()
  const [issued, setIssued] = useState<SiteEventSourceKeyResponse | null>(null)
  const input = inputs.find((candidate) => candidate.inputId === issued?.resource.inputId)
  // An input is never removed, so one the list lacks is new and the list not read since.
  const current =
    canManage && (!input || input.keyPrefix === issued?.resource.keyPrefix) ? issued : null

  return (
    <ShowIssuedKeyProvider value={setIssued}>
      {children}
      <Modal
        opened={current !== null}
        onClose={() => setIssued(null)}
        title={current?.resource.inputName}
      >
        {current && (
          <OneTimeSecret title={t(($) => $.settings.eventSources.keyNotice)} value={current.key} />
        )}
      </Modal>
    </ShowIssuedKeyProvider>
  )
}
