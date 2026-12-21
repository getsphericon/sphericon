import { Alert, Box, Button, Group, Stack, Text } from '@mantine/core'
import { useQuery } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'
import type * as z from 'zod'

import { CodeBlock } from '../../components/CodeBlock.tsx'
import { chosen } from '../../forms/chosen.ts'
import { refusedBy } from '../../forms/refusals.ts'
import type { Refused } from '../../forms/refusals.ts'
import { submitForm } from '../../forms/submitForm.ts'
import { useAppForm } from '../../forms/useAppForm.ts'
import {
  SiteAutomationsCreateHttpStepPreviewBody as zSiteAutomationsPreviewHttpStepBody,
  siteContactsListQueryPageSizeMax,
} from '../../generated/site-orval/forms.ts'
import { useSiteAutomationsCreateHttpStepPreview } from '../../generated/site-orval/site-automations/site-automations.ts'
import { getSiteContactsListQueryOptions } from '../../generated/site-orval/site-contacts/site-contacts.ts'
import { useMutationFeedback } from '../../hooks/useMutationFeedback.ts'
import { Route as workspaceRoute } from '../../routes/workspaces/$workspaceId/route.tsx'
import { contactIdentifier } from '../../utils/contactName.ts'

// The dry run's own small form (ADR 0203): the Contact, none chosen until the person picks one.
// The body is the step's, which its own form edits.
const dryRunSchema = zSiteAutomationsPreviewHttpStepBody.pick({ contactId: true }).extend({
  contactId: chosen(zSiteAutomationsPreviewHttpStepBody.shape.contactId),
})
type DryRunValues = z.input<typeof dryRunSchema>

// The dry run of an HTTP step's body: the server renders the body being edited for a chosen
// Contact and checks it is valid JSON, calling nothing, so the body is checked before it is saved.
// None chosen is the form's error, a refusal of the Contact shows under it, and one that names no
// field is the toast. It sits in the step's form, and a form cannot nest, so its button submits it
// by hand.
export function HttpDryRun({ body }: { body: string }) {
  const actionFeedback = useMutationFeedback()

  const { t } = useTranslation()
  const { workspaceId } = workspaceRoute.useParams()
  const start: DryRunValues = { contactId: null }
  const form = useAppForm({
    defaultValues: start,
    validators: {
      onDynamic: dryRunSchema,
      onSubmitAsync: async ({ value, formApi }): Promise<Refused> =>
        refusedBy(formApi, render(value.contactId)),
    },
  })
  const contacts = useQuery(
    getSiteContactsListQueryOptions(workspaceId, {
      page: 1,
      pageSize: siteContactsListQueryPageSizeMax,
    }),
  )
  const dryRun = useSiteAutomationsCreateHttpStepPreview({
    mutation: {
      meta: { invalidates: false },
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.automations.httpDryRunError),
          form,
        ),
    },
  })
  async function render(contactId: DryRunValues['contactId']) {
    if (contactId !== null) {
      await dryRun.mutateAsync({ workspaceId, data: { body, contactId } })
    }
  }
  const result = dryRun.data

  return (
    <Stack gap="xs">
      <form.AppField name="contactId">
        {(f) => (
          <f.SelectField
            label={t(($) => $.automations.httpDryRunContactLabel)}
            placeholder={t(($) => $.automations.httpDryRunContactPlaceholder)}
            searchable
            data={(contacts.data?.items ?? []).map((contact) => ({
              value: contact.id,
              label: contactIdentifier(contact) ?? contact.id,
            }))}
            inputContainer={(input) => (
              <Group gap="xs" wrap="nowrap">
                <Box flex={1}>{input}</Box>
                <Button
                  variant="default"
                  loading={dryRun.isPending}
                  onClick={() => void submitForm(form)}
                >
                  {t(($) => $.automations.httpDryRun)}
                </Button>
              </Group>
            )}
          />
        )}
      </form.AppField>
      {result?.errorKind ? (
        <Alert color="red" title={t(($) => $.automations.httpDryRunInvalid)}>
          {result.detail}
        </Alert>
      ) : null}
      {result?.body === undefined ? null : (
        <Stack gap={4}>
          <Text size="sm">{t(($) => $.automations.httpDryRunRendered)}</Text>
          <CodeBlock>{result.body}</CodeBlock>
        </Stack>
      )}
    </Stack>
  )
}
