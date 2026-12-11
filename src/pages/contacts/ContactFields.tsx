import { Stack } from '@mantine/core'
import { useSelector } from '@tanstack/react-form'
import { useQuery } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'

import { CountryFlag } from '../../components/CountryFlag.tsx'
import { submitRefusals } from '../../forms/refusals.ts'
import { withForm } from '../../forms/useAppForm.ts'
import { siteTagsListOptions } from '../../generated/site/@tanstack/react-query.gen.ts'
import { zSiteUpdateContactInput } from '../../generated/site/zod.gen.ts'
import { Route as workspaceRoute } from '../../routes/workspaces/$workspaceId/route.tsx'
import { countryOptions } from '../../utils/countries.ts'
import { TIME_ZONES } from '../../utils/datetime.ts'
import { blankContact } from './contactSchema.ts'

// The fields of a Contact, which its create modal and its edit page both render in a form of their
// own. Identity is multi-key: subject_id / email / phone are alias keys, any of which may be absent
// (ADR 0002). A text it has none of is '', an unchosen zone, country or birthday null (ADR 0203).
// The subject id and the custom fields come from the tracker and the API, so they are not edited
// here. The profile (zone, country, city, locale, birthday, photo) usually comes from the tracker
// too: the create modal leaves it out (`profile={false}`), and the edit page shows it.
export const ContactFields = withForm({
  defaultValues: blankContact,
  validators: { onDynamic: zSiteUpdateContactInput, onSubmitAsync: submitRefusals },
  props: { profile: true },
  render: function Render({ form, profile }) {
    const { t } = useTranslation()
    const { workspaceId } = workspaceRoute.useParams()
    const timeZone = useSelector(form.store, (state) => state.values.timeZone)
    const country = useSelector(form.store, (state) => state.values.country)
    // A stored zone the list lacks (an alias) stays selectable.
    const zones =
      timeZone === null || TIME_ZONES.includes(timeZone) ? TIME_ZONES : [...TIME_ZONES, timeZone]
    const tags = useQuery(siteTagsListOptions({ path: { workspaceId } })).data?.items ?? []
    const knownTags = tags.map((tag) => tag.name)

    return (
      <Stack>
        <form.AppField name="email">
          {(field) => <field.TextField label={t(($) => $.table.email)} />}
        </form.AppField>
        {/* Digits typed without a dial code are read in the Contact's country, as the server reads
            a number without its code. PhoneInput takes the country once, when it mounts. */}
        <form.AppField name="phone">
          {(field) => (
            <field.PhoneField
              label={t(($) => $.table.phone)}
              {...(country ? { defaultCountry: country.toLowerCase() } : {})}
            />
          )}
        </form.AppField>
        <form.AppField name="firstName">
          {(field) => <field.TextField label={t(($) => $.table.firstName)} />}
        </form.AppField>
        <form.AppField name="lastName">
          {(field) => <field.TextField label={t(($) => $.table.lastName)} />}
        </form.AppField>
        {profile && (
          <>
            <form.AppField name="timeZone">
              {(field) => (
                <field.SelectField
                  label={t(($) => $.table.timeZone)}
                  data={zones}
                  searchable
                  clearable
                />
              )}
            </form.AppField>
            <form.AppField name="country">
              {(field) => (
                <field.SelectField
                  label={t(($) => $.table.country)}
                  data={countryOptions}
                  leftSection={country ? <CountryFlag code={country} /> : null}
                  searchable
                  clearable
                />
              )}
            </form.AppField>
            <form.AppField name="city">
              {(field) => <field.TextField label={t(($) => $.table.city)} />}
            </form.AppField>
            <form.AppField name="locale">
              {(field) => (
                <field.TextField
                  label={t(($) => $.table.locale)}
                  description={t(($) => $.table.localeHint)}
                />
              )}
            </form.AppField>
            <form.AppField name="birthday">
              {(field) => (
                <field.DateField label={t(($) => $.table.birthday)} valueFormat="LL" clearable />
              )}
            </form.AppField>
            <form.AppField name="avatar">
              {(field) => <field.TextField label={t(($) => $.table.avatar)} />}
            </form.AppField>
          </>
        )}
        <form.AppField name="tags">
          {(field) => <field.TagsField label={t(($) => $.table.tags)} data={knownTags} />}
        </form.AppField>
      </Stack>
    )
  },
})
