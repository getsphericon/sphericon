import { Alert, DataList, EmptyState, Loader, Select, Stack, Text, Title } from '@mantine/core'
import { useSuspenseQuery } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'

import { CopyField } from '../../../components/CopyField.tsx'
import { QueryBoundary } from '../../../components/QueryBoundary.tsx'
import { Setting } from '../../../components/Setting.tsx'
import { FormActions } from '../../../forms/FormActions.tsx'
import { refusedBy, refusalsAt, refusalsUnder } from '../../../forms/refusals.ts'
import type { Refused } from '../../../forms/refusals.ts'
import { SaveForm } from '../../../forms/SaveForm.tsx'
import { parseSchema, settingsDefaults, useSchemaParts } from '../../../forms/schemaForm.ts'
import { useAppForm } from '../../../forms/useAppForm.ts'
import { SiteReceptionInput as zSiteReceptionInput } from '../../../generated/site-orval/forms.ts'
import type {
  SiteConsentForm,
  SiteReception,
  SiteReceptionInput,
} from '../../../generated/site-orval/models.ts'
import {
  getSiteConnectionsGetReceptionSuspenseQueryOptions,
  getSiteConnectionsListConsentFormsSuspenseQueryOptions,
  useSiteConnectionsPutReception,
} from '../../../generated/site-orval/site-connections/site-connections.ts'
import { useMutationFeedback } from '../../../hooks/useMutationFeedback.ts'
import { BusinessEventDeliveries } from './BusinessEventDeliveries.tsx'

interface DirectReceptionProps {
  workspaceId: string
  connectionId: string
  settingsSchema: string
  consentForms: SiteConsentForm[]
  // The forms belong to the account: they are read for the Connection, not from the catalog.
  accountConsentForms: boolean
  showHistory: boolean
  canConfigure: boolean
}

export function DirectReception(props: DirectReceptionProps) {
  const { workspaceId, connectionId, canConfigure, showHistory } = props
  const { t } = useTranslation()
  const { data: reception } = useSuspenseQuery(
    getSiteConnectionsGetReceptionSuspenseQueryOptions(workspaceId, connectionId),
  )
  // A Provider with topics registers an address for each of them, so the Connection's own address is
  // nothing to copy while the reception is not saved.
  const address = reception.configured || !showHistory ? reception.address : null
  const hinted =
    !reception.configured && !showHistory && canConfigure && asksForSecret(props.settingsSchema)
  return (
    <Stack>
      <Title order={2}>{t(($) => $.settings.reception.title)}</Title>
      <DataList orientation="vertical">
        <Setting
          label={t(($) => $.settings.reception.address)}
          editLabel={canConfigure ? t(($) => $.settings.reception.edit) : undefined}
          title={t(($) => $.settings.reception.title)}
          errorTitle={t(($) => $.settings.reception.saveError)}
          value={
            address && (
              <Stack gap="xs">
                <CopyField
                  label={t(($) => $.settings.reception.address)}
                  value={address}
                  rightSectionPointerEvents="all"
                />
                {hinted && (
                  <Text variant="description" size="sm" c="dimmed">
                    {t(($) => $.settings.reception.addressHint)}
                  </Text>
                )}
              </Stack>
            )
          }
          renderForm={(close) => <ReceptionForm {...props} reception={reception} close={close} />}
        />
      </DataList>
      {(showHistory || reception.configured) && (
        <BusinessEventDeliveries
          workspaceId={workspaceId}
          connectionId={connectionId}
          canRetry={canConfigure}
        />
      )}
    </Stack>
  )
}

function asksForSecret(settingsSchema: string) {
  return Object.values(parseSchema(settingsSchema).properties ?? {}).some(
    (property) => typeof property === 'object' && property.writeOnly === true,
  )
}

function ReceptionForm({
  workspaceId,
  connectionId,
  settingsSchema,
  consentForms,
  accountConsentForms,
  reception,
  close,
}: Pick<
  DirectReceptionProps,
  'workspaceId' | 'connectionId' | 'settingsSchema' | 'consentForms' | 'accountConsentForms'
> & {
  reception: SiteReception
  close: () => void
}) {
  const { t } = useTranslation()
  const feedback = useMutationFeedback()
  const setup = useSchemaParts()
  // Once saved, a secret left blank keeps its stored value, so nothing has to be typed again.
  const saved = reception.configured
  const defaultValues: SiteReceptionInput = {
    ...(saved ? { values: reception.values, secrets: {} } : settingsDefaults(settingsSchema)),
    // A pick of an account's form stays though the form is no longer listed.
    consentQuestions: accountConsentForms
      ? reception.consentQuestions
      : Object.fromEntries(
          Object.entries(reception.consentQuestions).filter(([formId, questionId]) =>
            consentForms
              .find(({ id }) => id === formId)
              ?.questions.some(({ id }) => id === questionId),
          ),
        ),
  }
  const form = useAppForm({
    defaultValues,
    validators: {
      onDynamic: zSiteReceptionInput,
      onSubmitAsync: async ({ value, formApi }): Promise<Refused> =>
        refusedBy(formApi, submit(value)),
    },
  })
  const save = useSiteConnectionsPutReception({
    mutation: {
      onSuccess: () => {
        close()
        feedback.success(t(($) => $.settings.reception.saved))
      },
      onError: (error) =>
        feedback.error(
          error,
          t(($) => $.settings.reception.saveError),
          form,
        ),
    },
  })
  async function submit(data: SiteReceptionInput) {
    return save.mutateAsync({ workspaceId, connectionId, data })
  }
  return (
    <SaveForm form={form} pending={save.isPending}>
      <Stack>
        {settingsSchema && (
          <form.AppField name="values" validators={setup.validators}>
            {(field) => (
              <field.SettingsField
                secrets="secrets"
                schema={settingsSchema}
                parts={setup.parts}
                editing={
                  saved
                    ? { secretNote: t(($) => $.settings.integrations.fields.secretKeep) }
                    : undefined
                }
              />
            )}
          </form.AppField>
        )}
        <form.AppField name="consentQuestions">
          {(field) => {
            const refusals = refusalsAt({ consentQuestions: field.state.meta }, 'consentQuestions')
            const questions = {
              value: field.state.value,
              onChange: field.handleChange,
              errorOf: (formId: string) => refusalsUnder(refusals, formId)[0]?.message,
            }
            return accountConsentForms ? (
              <QueryBoundary
                errorTitle={t(($) => $.settings.reception.consentFormsError)}
                fallback={<Loader />}
              >
                <AccountConsentQuestions
                  workspaceId={workspaceId}
                  connectionId={connectionId}
                  {...questions}
                />
              </QueryBoundary>
            ) : (
              <ConsentQuestions forms={consentForms} {...questions} />
            )
          }}
        </form.AppField>
        <FormActions onCancel={close} loading={save.isPending} />
      </Stack>
    </SaveForm>
  )
}

interface ConsentQuestionsProps {
  value: Record<string, string>
  onChange: (value: Record<string, string>) => void
  errorOf: (formId: string) => string | undefined
}

function AccountConsentQuestions({
  workspaceId,
  connectionId,
  ...props
}: ConsentQuestionsProps & { workspaceId: string; connectionId: string }) {
  const { t } = useTranslation()
  const { data } = useSuspenseQuery(
    getSiteConnectionsListConsentFormsSuspenseQueryOptions(workspaceId, connectionId),
  )
  // A saved pick of a form that is no longer listed is shown, so that it can be taken back.
  const unlisted = Object.keys(props.value)
    .filter((id) => !data.forms.some((form) => form.id === id))
    .map((id) => ({ id, displayName: id, questions: [] }))
  const forms = [...data.forms, ...unlisted]
  return (
    <>
      {forms.length === 0 ? (
        <EmptyState title={t(($) => $.settings.reception.noConsentForms)} />
      ) : (
        <ConsentQuestions forms={forms} {...props} />
      )}
      {data.incomplete && (
        <Text variant="description" size="sm" c="dimmed">
          {t(($) => $.settings.reception.consentFormsIncomplete)}
        </Text>
      )}
    </>
  )
}

// The question of each form whose ticked answer is marketing consent.
function ConsentQuestions({
  forms,
  value,
  onChange,
  errorOf,
}: ConsentQuestionsProps & { forms: SiteConsentForm[] }) {
  const { t } = useTranslation()
  return forms.map((entry) => {
    const selected = value[entry.id]
    const question = entry.questions.find(({ id }) => id === selected)
    return (
      <Stack key={entry.id} gap="xs">
        <Select
          clearable
          label={t(($) => $.settings.reception.consentQuestion, { form: entry.displayName })}
          data={[
            ...entry.questions.map(({ id, wording }) => ({ value: id, label: wording })),
            ...(selected && !question
              ? [{ value: selected, label: t(($) => $.settings.reception.unlistedQuestion) }]
              : []),
          ]}
          value={selected ?? null}
          error={errorOf(entry.id)}
          onChange={(id) => {
            const next = { ...value }
            if (id) {
              next[entry.id] = id
            } else {
              delete next[entry.id]
            }
            onChange(next)
          }}
        />
        {question?.required && (
          <Alert color="yellow">{t(($) => $.settings.reception.requiredQuestionWarning)}</Alert>
        )}
      </Stack>
    )
  })
}
