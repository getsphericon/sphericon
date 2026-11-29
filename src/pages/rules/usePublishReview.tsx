import { Modal } from '@mantine/core'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'

import { PublishReview } from './PublishReview.tsx'

// What a Publish asks to confirm: the Rule, and the publish to run once confirmed.
interface PublishRequest {
  ruleId: string
  publish: () => void
}

// usePublishReview is the last look before Publish arms a Rule's draft: every Publish asks first,
// with the review of the draft (ADR 0132). It holds nothing back: Publish runs once the person
// confirms, and Cancel runs nothing. `modal` is placed once in the page, outside the row of
// buttons and menus.
export function usePublishReview() {
  const { t } = useTranslation()
  const [pending, setPending] = useState<PublishRequest | null>(null)
  const modal = (
    <Modal
      opened={pending !== null}
      onClose={() => setPending(null)}
      title={t(($) => $.rules.publishReview.title)}
    >
      {pending !== null && (
        <PublishReview
          ruleId={pending.ruleId}
          onCancel={() => setPending(null)}
          onConfirm={() => {
            setPending(null)
            pending.publish()
          }}
        />
      )}
    </Modal>
  )
  return { review: setPending, modal }
}
