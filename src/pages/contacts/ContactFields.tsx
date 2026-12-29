import { SimpleGrid, Stack } from '@mantine/core'
import { useSelector } from '@tanstack/react-form'
import { useTranslation } from 'react-i18next'

import { CountryFlag } from '../../components/CountryFlag.tsx'
import { QueryBoundary } from '../../components/QueryBoundary.tsx'
import { BlockSkeleton } from '../../components/Skeletons.tsx'
import { submitRefusals } from '../../forms/refusals.ts'
import { withForm } from '../../forms/useAppForm.ts'
import { SiteUpdateContactInput as zSiteUpdateContactInput } from '../../generated/site-orval/forms.ts'
import { Route as workspaceRoute } from '../../routes/workspaces/$workspaceId/route.tsx'
import { countryOptions } from '../../utils/countries.ts'
import { TIME_ZONES } from '../../utils/datetime.ts'
import { blankContact } from './contactSchema.ts'
import { TagSuggestions } from './TagSuggestions.tsx'

// The fields of a Contact, which its create modal and its edit page both render in a form of their
// own. Identity is multi-key: subject_id / email / phone are alias keys, any of which may be absent
// (ADR 0002). A text it has none of is '', an unchosen zone, country or birthday null (ADR 0203).
// The subject id comes from the tracker and the API, so it is not edited; the edit page has the
// custom fields below these (CustomFieldsEditor). The profile (zone, country, city, locale, birthday, photo) usually comes from the tracker
// too: the create modal leaves it out (`profile={false}`), and the edit page shows it, in two columns where there is room. The edit
// page sets `phoneNote` when saving would replace a number that has a Confirmation (ADR 0274).
export const ContactFields = withForm({
  defaultValues: blankContact,
  validators: { onDynamic: zSiteUpdateContactInput, onSubmitAsync: submitRefusals },
  props: { profile: true, phoneNote: false },
  render: function Render({ form, profile, phoneNote }) {
    const { t } = useTranslation()
    const { workspaceId } = workspaceRoute.useParams()
    const timeZone = useSelector(form.store, (state) => state.values.timeZone)
    const country = useSelector(form.store, (state) => state.values.country)
    // A stored zone the list lacks (an alias) stays selectable.
    const zones =
      timeZone === null || TIME_ZONES.includes(timeZone) ? TIME_ZONES : [...TIME_ZONES, timeZone]

    return (
      <Stack>
        <SimpleGrid cols={profile ? { base: 1, md: 2 } : 1}>
          <form.AppField name="email">
            {(field) => <field.TextField label={t(($) => $.table.email)} />}
          </form.AppField>
          {/* Digits typed without a dial code are read in the Contact's country, as the server reads
            a number without its code. PhoneInput takes the country once, when it mounts. */}
          <form.AppField name="phone">
            {(field) => (
              <field.PhoneField
                label={t(($) => $.table.phone)}
                {...(phoneNote ? { description: t(($) => $.form.phoneConsentNotCarried) } : {})}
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
        </SimpleGrid>
        <QueryBoundary fallback={<BlockSkeleton />} errorTitle={t(($) => $.alerts.loadErrorTitle)}>
          <TagSuggestions workspaceId={workspaceId}>
            {(knownTags) => (
              <form.AppField name="tags">
                {(field) => <field.TagsField label={t(($) => $.table.tags)} data={knownTags} />}
              </form.AppField>
            )}
          </TagSuggestions>
        </QueryBoundary>
      </Stack>
    )
  },
})
