import { Alert, Fieldset, Stack } from '@mantine/core'
import { useSelector } from '@tanstack/react-form'
import { useTranslation } from 'react-i18next'
import * as z from 'zod'

import { draftErrors } from '../../../components/conditions/condition.ts'
import { EventMatcherEditor } from '../../../components/matcher/EventMatcherEditor.tsx'
import { matcherRead } from '../../../components/matcher/matcherDraft.ts'
import type { MatcherDraft } from '../../../components/matcher/matcherDraft.ts'
import { FormActions } from '../../../forms/FormActions.tsx'
import {
  NO_REFUSALS,
  placeRefusals,
  refusalsUnder,
  submitRefusal,
} from '../../../forms/refusals.ts'
import type { Refused } from '../../../forms/refusals.ts'
import { SaveForm } from '../../../forms/SaveForm.tsx'
import { useAppForm } from '../../../forms/useAppForm.ts'
import { useBoundField } from '../../../forms/useBoundField.ts'
import { useRefusals } from '../../../forms/useRefusals.ts'
import { SiteWorkspaceResultInput as zSiteWorkspaceResultInput } from '../../../generated/site-orval/forms.ts'
import type { SiteWorkspaceResultInput } from '../../../generated/site-orval/models.ts'
import { useMutationFeedback } from '../../../hooks/useMutationFeedback.ts'

// The field's value is held untyped: a draft's filter nests without end, past what TypeScript reads
// of a form's values. Its readers name its type.
const heldDraft = z.custom<MatcherDraft>()
const formSchema = zSiteWorkspaceResultInput.extend({ matcher: z.unknown() })

// The matcher a draft sends, to tell a changed Event from a redrawn one.
function sentMatcher(draft: MatcherDraft) {
  return JSON.stringify(matcherRead(draft, 'result')[0]?.matcher)
}

// The Event the Result counts, with the control of an Automation's goal (ADR 0133), and what was
// refused of its parts, at them.
function MatcherControl({
  submitted,
}: {
  // The form was sent: what the filter still lacks shows.
  submitted: boolean
}) {
  const { t } = useTranslation()
  const { field } = useBoundField<MatcherDraft>()
  const value = field.state.value
  const refusals = useRefusals()
  const messageAt = (part: string) =>
    refusalsUnder(refusals, part).find(({ path }) => path === '')?.message
  const lacking =
    submitted && matcherRead(value, 'result')[0]?.incomplete === true
      ? draftErrors(value.filter, 'eventFilter')
      : NO_REFUSALS
  return (
    <EventMatcherEditor
      label={t(($) => $.settings.results.eventLabel)}
      draft={value}
      onChange={field.handleChange}
      use="result"
      actionError={messageAt('selection.action')}
      channelsError={messageAt('selection.channels')}
      filterErrors={[...lacking, ...refusalsUnder(refusals, 'filter')]}
    />
  )
}

// The form of a Result: its name and its Event. `save` sends the write; with none (a person who may
// not change the list) the Result is only shown.
export function ResultForm({
  name,
  matcher,
  save,
  onCancel,
  pending = false,
  counted = false,
}: {
  name: string
  matcher: MatcherDraft
  save?: (result: SiteWorkspaceResultInput) => Promise<void>
  pending?: boolean
  // Closes the dialog the form is in, beside Save.
  onCancel?: () => void
  // The Result is in the list and has figures, which a changed Event counts anew.
  counted?: boolean
}) {
  const { t } = useTranslation()
  const feedback = useMutationFeedback()
  const held: unknown = matcher
  const form = useAppForm({
    defaultValues: { name, matcher: held },
    validators: {
      onDynamic: formSchema,
      onSubmitAsync: async ({ value, formApi }): Promise<Refused> => {
        const [read] = matcherRead(heldDraft.parse(value.matcher), 'result')
        if (read?.incomplete === true) {
          return { form: 'incomplete', fields: {} }
        }
        try {
          // A Result with no action is sent as one, for the server to refuse at its field.
          await save?.({
            name: value.name,
            matcher: read?.matcher ?? { selection: { kind: 'customer', action: '' } },
          })
          return undefined
        } catch (error) {
          feedback.error(
            error,
            t(($) => $.settings.results.saveError),
            formApi,
          )
          return submitRefusal(placeRefusals(formApi, error))
        }
      },
    },
  })
  const submitted = useSelector(form.store, (state) => state.submissionAttempts > 0)
  const recounts = useSelector(
    form.store,
    (state) =>
      counted && sentMatcher(heldDraft.parse(state.values.matcher)) !== sentMatcher(matcher),
  )

  return (
    <>
      <SaveForm form={form} pending={pending}>
        <Fieldset variant="unstyled" m={0} p={0} disabled={save === undefined}>
          <Stack>
            <form.AppField name="name">
              {(field) => (
                <field.TextField
                  label={t(($) => $.settings.results.nameLabel)}
                  withAsterisk
                  data-autofocus
                />
              )}
            </form.AppField>
            <form.AppField name="matcher">
              {() => <MatcherControl submitted={submitted} />}
            </form.AppField>
            {recounts ? (
              <Alert color="yellow">{t(($) => $.settings.results.recountWarning)}</Alert>
            ) : null}
            {save === undefined ? null : <FormActions onCancel={onCancel} loading={pending} />}
          </Stack>
        </Fieldset>
      </SaveForm>
      <form.AppForm>
        <form.LeaveGuard message={t(($) => $.leave.message)} pending={pending} />
      </form.AppForm>
    </>
  )
}
