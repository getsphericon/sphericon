import { Alert, Button, DataList, Group, Select, Stack, Title } from '@mantine/core'
import { useSuspenseQuery } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'

import { CopyField } from '../../../components/CopyField.tsx'
import { refusedBy, refusalsAt, refusalsUnder } from '../../../forms/refusals.ts'
import type { Refused } from '../../../forms/refusals.ts'
import { SaveForm } from '../../../forms/SaveForm.tsx'
import { schemaDefaults, useSchemaParts } from '../../../forms/schemaForm.ts'
import { useAppForm } from '../../../forms/useAppForm.ts'
import { SiteReceptionInput as zSiteReceptionInput } from '../../../generated/site-orval/forms.ts'
import type {
  SiteConsentForm,
  SiteReception,
  SiteReceptionInput,
} from '../../../generated/site-orval/models.ts'
import {
  getSiteConnectionsGetReceptionSuspenseQueryOptions,
  useSiteConnectionsPutReception,
} from '../../../generated/site-orval/site-connections/site-connections.ts'
import { useMutationFeedback } from '../../../hooks/useMutationFeedback.ts'
import { Setting } from './Setting.tsx'
import { StoreOrderEvents } from './StoreOrderEvents.tsx'

interface DirectReceptionProps {
  workspaceId: string
  connectionId: string
  settingsSchema: string
  consentForms: SiteConsentForm[]
  showHistory: boolean
  canConfigure: boolean
}

export function DirectReception(props: DirectReceptionProps) {
  const { workspaceId, connectionId, canConfigure, showHistory } = props
  const { t } = useTranslation()
  const { data: reception } = useSuspenseQuery(
    getSiteConnectionsGetReceptionSuspenseQueryOptions(workspaceId, connectionId),
  )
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
            reception.address && (
              <CopyField
                label={t(($) => $.settings.reception.address)}
                value={reception.address}
                rightSectionPointerEvents="all"
              />
            )
          }
          renderForm={(close) => <ReceptionForm {...props} reception={reception} close={close} />}
        />
      </DataList>
      {(showHistory || reception.address) && (
        <StoreOrderEvents
          workspaceId={workspaceId}
          connectionId={connectionId}
          canRetry={canConfigure}
        />
      )}
    </Stack>
  )
}

function ReceptionForm({
  workspaceId,
  connectionId,
  settingsSchema,
  consentForms,
  reception,
  close,
}: Pick<
  DirectReceptionProps,
  'workspaceId' | 'connectionId' | 'settingsSchema' | 'consentForms'
> & {
  reception: SiteReception
  close: () => void
}) {
  const { t } = useTranslation()
  const feedback = useMutationFeedback()
  const setup = useSchemaParts()
  const form = useAppForm({
    defaultValues: {
      settings: schemaDefaults(settingsSchema),
      consentQuestions: Object.fromEntries(
        Object.entries(reception.consentQuestions).filter(([formId, questionId]) =>
          consentForms
            .find(({ id }) => id === formId)
            ?.questions.some(({ id }) => id === questionId),
        ),
      ),
    },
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
          <form.AppField name="settings" validators={setup.validators}>
            {(field) => <field.SchemaField schema={settingsSchema} parts={setup.parts} />}
          </form.AppField>
        )}
        <form.AppField name="consentQuestions">
          {(field) => {
            const refusals = refusalsAt({ consentQuestions: field.state.meta }, 'consentQuestions')
            return consentForms.map((entry) => {
              const selected = field.state.value[entry.id]
              const question = entry.questions.find(({ id }) => id === selected)
              return (
                <Stack key={entry.id} gap="xs">
                  <Select
                    clearable
                    label={t(($) => $.settings.reception.consentQuestion, {
                      form: entry.displayName,
                    })}
                    data={entry.questions.map(({ id, wording }) => ({ value: id, label: wording }))}
                    value={question?.id ?? null}
                    error={refusalsUnder(refusals, entry.id)[0]?.message}
                    onChange={(id) => {
                      const next = { ...field.state.value }
                      if (id) {
                        next[entry.id] = id
                      } else {
                        delete next[entry.id]
                      }
                      field.handleChange(next)
                    }}
                  />
                  {question?.required && (
                    <Alert color="yellow">
                      {t(($) => $.settings.reception.requiredQuestionWarning)}
                    </Alert>
                  )}
                </Stack>
              )
            })
          }}
        </form.AppField>
        <Group justify="end">
          <Button type="button" variant="default" onClick={close}>
            {t(($) => $.actions.cancel)}
          </Button>
          <Button type="submit" loading={save.isPending}>
            {t(($) => $.actions.save)}
          </Button>
        </Group>
      </Stack>
    </SaveForm>
  )
}
