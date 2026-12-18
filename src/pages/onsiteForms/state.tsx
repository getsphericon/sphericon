import { Badge, Group } from '@mantine/core'
import { useTranslation } from 'react-i18next'

import type { SiteOnsiteFormFormat, SiteOnsiteFormStatus } from '../../generated/site/types.gen.ts'

export function FormFormat({ format }: { format: SiteOnsiteFormFormat }) {
  const { t } = useTranslation()
  const labels = {
    popup: t(($) => $.onsiteForms.formatPopup),
    'slide-in': t(($) => $.onsiteForms.formatSlideIn),
    bar: t(($) => $.onsiteForms.formatBar),
    embedded: t(($) => $.onsiteForms.formatEmbedded),
  }
  return labels[format]
}

export function FormStatus({ form }: { form: SiteOnsiteFormStatus }) {
  const { t } = useTranslation()
  const active = form.activityState === 'active'
  const activity = active ? t(($) => $.onsiteForms.active) : t(($) => $.onsiteForms.inactive)
  return (
    <Group gap="xs">
      <Badge color={active ? 'green' : 'gray'} variant="light">
        {form.archivedAt ? t(($) => $.archive.archived) : activity}
      </Badge>
      {form.draftVersion !== null && (
        <Badge variant="outline">{t(($) => $.onsiteForms.draft)}</Badge>
      )}
    </Group>
  )
}
