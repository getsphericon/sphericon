import { Button, Group, Select, Stack, TagsInput, TextInput } from '@mantine/core'
import { DateInput } from '@mantine/dates'
import { useQuery } from '@tanstack/react-query'
import { useMemo } from 'react'
import { useTranslation } from 'react-i18next'

import { CountryFlag } from '../../components/CountryFlag.tsx'
import { ButtonLink } from '../../components/RouterLink.tsx'
import { siteTagsListOptions } from '../../generated/site/@tanstack/react-query.gen.ts'
import type { ResourceFormProps } from '../../resources/defineResource.tsx'
import { Route as contactsRoute } from '../../routes/workspaces/$workspaceId/contacts/index.tsx'
import { Route as workspaceRoute } from '../../routes/workspaces/$workspaceId/route.tsx'
import { countryOptions } from '../../utils/countries.ts'
import { TIME_ZONES } from '../../utils/datetime.ts'
import type { ContactBody, ContactValues } from './contactSchema.ts'

// Identity is multi-key: subject_id / email / phone are alias keys, any of which may be absent
// (ADR 0002). The form holds the /site Contact as it is (ADR 0203): a text it has none of is '',
// an unchosen zone, country or birthday null. The subject id and the custom fields come from the
// tracker and the API, so they are not edited here.
export function ContactForm({
  form,
  isPending,
  onSubmit,
  onCancel,
}: ResourceFormProps<ContactBody, ContactValues>) {
  const { t } = useTranslation()
  const { workspaceId } = workspaceRoute.useParams()
  // A stored zone the list lacks (an alias) stays selectable.
  const timeZone = form.values.timeZone
  const zones =
    timeZone === null || TIME_ZONES.includes(timeZone) ? TIME_ZONES : [...TIME_ZONES, timeZone]
  const tagsQuery = useQuery(siteTagsListOptions({ path: { workspaceId } }))
  const knownTags = useMemo(
    () => tagsQuery.data?.items.map((tag) => tag.name) ?? [],
    [tagsQuery.data],
  )

  return (
    <form onSubmit={form.onSubmit(onSubmit)}>
      <Stack>
        <TextInput label={t(($) => $.table.email)} {...form.getInputProps('email')} />
        <TextInput label={t(($) => $.table.phone)} {...form.getInputProps('phone')} />
        <TextInput label={t(($) => $.table.firstName)} {...form.getInputProps('firstName')} />
        <TextInput label={t(($) => $.table.lastName)} {...form.getInputProps('lastName')} />
        <Select
          label={t(($) => $.table.timeZone)}
          {...form.getInputProps('timeZone')}
          data={zones}
          searchable
          clearable
        />
        <Select
          label={t(($) => $.table.country)}
          {...form.getInputProps('country')}
          data={countryOptions}
          leftSection={form.values.country ? <CountryFlag code={form.values.country} /> : null}
          searchable
          clearable
        />
        <TextInput label={t(($) => $.table.city)} {...form.getInputProps('city')} />
        <TextInput
          label={t(($) => $.table.locale)}
          description={t(($) => $.table.localeHint)}
          {...form.getInputProps('locale')}
        />
        <DateInput
          label={t(($) => $.table.birthday)}
          {...form.getInputProps('birthday')}
          valueFormat="LL"
          clearable
        />
        <TextInput label={t(($) => $.table.avatar)} {...form.getInputProps('avatar')} />
        <TagsInput
          label={t(($) => $.table.tags)}
          data={knownTags}
          {...form.getInputProps('tags')}
        />

        <Group justify="flex-end">
          {onCancel ? (
            <Button variant="default" onClick={onCancel}>
              {t(($) => $.actions.cancel)}
            </Button>
          ) : (
            <ButtonLink variant="default" to={contactsRoute.to} params={{ workspaceId }}>
              {t(($) => $.actions.cancel)}
            </ButtonLink>
          )}
          <Button type="submit" loading={isPending}>
            {t(($) => $.actions.save)}
          </Button>
        </Group>
      </Stack>
    </form>
  )
}
