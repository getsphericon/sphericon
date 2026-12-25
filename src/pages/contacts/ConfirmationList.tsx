import { useTranslation } from 'react-i18next'

import type { DestinationConfirmation } from '../../generated/site-orval/models.ts'
import { useConfirmationProvenances } from '../../hooks/useConsentLabels.ts'
import { useFormat } from '../../hooks/useFormat.ts'
import { AttributeList } from './AttributeList.tsx'

// A Destination's Confirmation as one list for the email and the SMS section: how and when it was
// given, and the evidence an import or the API brought with it, only the parts it brought. The
// section names its first row, which each Channel words its own way.
export function ConfirmationList({
  confirmation,
  confirmedAtLabel,
}: {
  confirmation: DestinationConfirmation
  confirmedAtLabel: string
}) {
  const { t } = useTranslation()
  const { formatDateTime } = useFormat()
  const provenances = useConfirmationProvenances()
  const evidence = [
    { label: t(($) => $.contacts.emailWording), value: confirmation.wording },
    { label: t(($) => $.contacts.emailSource), value: confirmation.source },
    { label: t(($) => $.contacts.emailBrand), value: confirmation.brand },
  ].flatMap(({ label, value }) => (value ? [{ label, value }] : []))
  return (
    <AttributeList
      rows={[
        { label: confirmedAtLabel, value: formatDateTime(confirmation.confirmedAt) },
        {
          label: t(($) => $.contacts.emailProvenance),
          value: provenances[confirmation.provenance],
        },
        ...evidence,
        ...(confirmation.captured
          ? [{ label: t(($) => $.contacts.emailCounts), value: t(($) => $.contacts.capturedOnly) }]
          : []),
      ]}
    />
  )
}
