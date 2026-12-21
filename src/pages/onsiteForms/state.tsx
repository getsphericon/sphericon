import { Badge, Group, Text } from '@mantine/core'
import { useTranslation } from 'react-i18next'

import { StatusLine } from '../../components/StatusLine.tsx'
import type {
  SiteOnsiteFormFormat,
  SiteOnsiteFormStatus,
} from '../../generated/site-orval/models.ts'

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

export function FormStatus({
  form,
  showDraft = true,
}: {
  form: SiteOnsiteFormStatus
  showDraft?: boolean
}) {
  const { t } = useTranslation()
  const active = form.activityState === 'active'
  const activity = active ? t(($) => $.onsiteForms.active) : t(($) => $.onsiteForms.inactive)
  return (
    <Group gap="xs">
      <Badge color={active ? 'green' : 'gray'} variant="light">
        {form.archivedAt ? t(($) => $.archive.archived) : activity}
      </Badge>
      {showDraft && form.draftVersion !== null && (
        <Badge variant="outline">{t(($) => $.onsiteForms.draft)}</Badge>
      )}
    </Group>
  )
}

export function OnsiteFormStatusLine({ form }: { form: SiteOnsiteFormStatus }) {
  const { t } = useTranslation()
  return (
    <StatusLine status={<FormStatus form={form} showDraft={false} />}>
      <Text size="sm">
        <FormFormat format={form.format} />
      </Text>
      <Text size="sm">
        {form.liveVersion === null
          ? t(($) => $.onsiteForms.noLiveVersion)
          : t(($) => $.onsiteForms.liveVersion, { version: form.liveVersion })}
      </Text>
      <Text size="sm">
        {form.draftVersion === null
          ? t(($) => $.onsiteForms.noDraftVersion)
          : t(($) => $.onsiteForms.draftVersion, { version: form.draftVersion })}
      </Text>
    </StatusLine>
  )
}
