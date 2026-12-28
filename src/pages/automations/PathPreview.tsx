import { Accordion, Button, Group, Modal, Select, Stack, Text } from '@mantine/core'
import { useDebouncedValue, useDisclosure } from '@mantine/hooks'
import { useSelector } from '@tanstack/react-form'
import { useQuery } from '@tanstack/react-query'
import { compact } from 'es-toolkit'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import * as z from 'zod'

import { ApiErrorAlert } from '../../components/ApiErrorAlert.tsx'
import { CodeBlock } from '../../components/CodeBlock.tsx'
import { chosen } from '../../forms/chosen.ts'
import { refusedBy } from '../../forms/refusals.ts'
import type { Refused } from '../../forms/refusals.ts'
import { submitForm } from '../../forms/submitForm.ts'
import { useAppForm } from '../../forms/useAppForm.ts'
import {
  JsonObject as zJsonObject,
  SiteAutomationPathPreviewsPreviewBody as zSiteAutomationPathPreviewsPreviewBody,
} from '../../generated/site-orval/forms.ts'
import { PathPreviewVersion, PreviewWaitOutcome } from '../../generated/site-orval/models.ts'
import type {
  PathPreviewResult,
  SiteAutomationResource,
} from '../../generated/site-orval/models.ts'
import { useSiteAutomationPathPreviewsPreview } from '../../generated/site-orval/site-automations/site-automations.ts'
import { getSiteContactsListQueryOptions } from '../../generated/site-orval/site-contacts/site-contacts.ts'
import { useFormat } from '../../hooks/useFormat.ts'
import { useMutationFeedback } from '../../hooks/useMutationFeedback.ts'
import { i18n } from '../../i18n.ts'
import { contactIdentifier } from '../../utils/contactName.ts'
import { jsonText } from '../../utils/jsonText.ts'
import { isOneOf } from '../../utils/oneOf.ts'
import { storedSteps } from './definition.ts'
import { stepSkipReason } from './effectFigures.ts'
import { PathPreviewWhatsApp } from './PathPreviewWhatsApp.tsx'
import { PathSteps } from './PathSteps.tsx'
import { StepEffects } from './StepEffects.tsx'

// A JSON object typed into a text area, which keeps the text as typed. A blank text supplies no
// object; one that is no JSON object blocks the preview.
const objectText = z.string().transform((text, ctx) => {
  if (!text.trim()) {
    return undefined
  }
  // Unreadable JSON leaves no data, which is no object either.
  const parsed = zJsonObject.safeParse(jsonText.safeParse(text).data)
  if (!parsed.success) {
    ctx.issues.push({
      code: 'custom',
      input: text,
      message: i18n.t(($) => $.automations.previewInvalidObject),
    })
    return z.NEVER
  }
  return parsed.data
})

// The samples typed by Step name; a blank one supplies no data, so it is left out.
const samples = z
  .record(z.string(), objectText)
  .transform((typed) =>
    Object.fromEntries(
      Object.entries(typed).flatMap(([name, sample]) => (sample ? [[name, sample]] : [])),
    ),
  )

const pathPreviewVersions = Object.values(PathPreviewVersion)

const previewSchema = zSiteAutomationPathPreviewsPreviewBody.extend({
  contactId: chosen(zSiteAutomationPathPreviewsPreviewBody.shape.contactId),
  eventProperties: objectText,
  awaitedSamples: samples,
  httpSamples: samples,
})
type PreviewValues = z.input<typeof previewSchema>

interface Props {
  workspaceId: string
  automation: SiteAutomationResource
}

export function PathPreview(props: Props) {
  const { t } = useTranslation()
  const [opened, { open, close }] = useDisclosure(false)
  const title = t(($) => $.automations.pathPreview)
  return (
    <>
      <Button variant="default" onClick={open}>
        {title}
      </Button>
      <Modal opened={opened} onClose={close} title={title} size="xl">
        {opened ? <PathPreviewForm {...props} /> : null}
      </Modal>
    </>
  )
}

function PathPreviewForm({ workspaceId, automation }: Props) {
  const actionFeedback = useMutationFeedback()

  const { t } = useTranslation()
  const [contactLabel, setContactLabel] = useState('')
  const [search, setSearch] = useState('')
  const [debouncedSearch] = useDebouncedValue(search, 250)
  const definitionOfVersion = (version: PreviewValues['version']) =>
    version === 'draft' ? automation.draft : automation.live
  const stepsOf = (version: PreviewValues['version']) => {
    const definition = definitionOfVersion(version)
    return definition ? storedSteps(definition.steps) : []
  }
  // The assumptions belong to the version they are made for: picking another starts them anew,
  // with a blank sample for each Event it awaits and each of its HTTP requests.
  const assumptions = (version: PreviewValues['version']) => ({
    version,
    waitOutcomes: {},
    awaitedSamples: Object.fromEntries(
      stepsOf(version)
        .filter((step) => step.type === 'wait_for_event')
        .map(({ name }) => [name, '']),
    ),
    httpSamples: Object.fromEntries(
      stepsOf(version)
        .filter((step) => step.type === 'http')
        .map(({ name }) => [name, '']),
    ),
    eventProperties: '',
  })
  const start: PreviewValues = {
    contactId: null,
    ...assumptions(automation.draft ? 'draft' : 'live'),
  }
  const form = useAppForm({
    defaultValues: start,
    validators: {
      onDynamic: previewSchema,
      onSubmitAsync: async ({ value, formApi }): Promise<Refused> =>
        refusedBy(formApi, run(previewSchema.parse(value))),
    },
  })
  const contactId = useSelector(form.store, (state) => state.values.contactId)
  const version = useSelector(form.store, (state) => state.values.version)
  const waitOutcomes = useSelector(form.store, (state) => state.values.waitOutcomes)
  const definition = definitionOfVersion(version)
  const steps = stepsOf(version)
  const waitSteps = steps.filter((step) => step.type === 'wait_for_event')
  const httpSteps = steps.filter((step) => step.type === 'http')
  const contacts = useQuery(
    getSiteContactsListQueryOptions(workspaceId, { search: debouncedSearch }),
  )
  const options = (contacts.data?.items ?? []).map((contact) => ({
    value: contact.id,
    label: contactIdentifier(contact) ?? contact.id,
  }))
  if (contactId && !options.some(({ value }) => value === contactId)) {
    options.push({ value: contactId, label: contactLabel })
  }
  const preview = useSiteAutomationPathPreviewsPreview({
    mutation: {
      meta: { invalidates: false },
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.automations.pathPreviewError),
          form,
        ),
    },
  })
  async function run({ eventProperties, ...values }: z.output<typeof previewSchema>) {
    await preview.mutateAsync({
      workspaceId,
      automationId: automation.id,
      data: eventProperties === undefined ? values : { ...values, eventProperties },
    })
  }
  const result = preview.data
  return (
    <Stack>
      <form.AppField name="contactId">
        {(field) => (
          <Select
            label={t(($) => $.automations.failedEnrollmentContact)}
            placeholder={t(($) => $.automations.httpDryRunContactPlaceholder)}
            searchable
            disabled={preview.isPending}
            filter={({ options: rows }) => rows}
            searchValue={search}
            onSearchChange={setSearch}
            value={contactId}
            onChange={(value, option) => {
              field.handleChange(value)
              setContactLabel(option?.label ?? '')
              preview.reset()
            }}
            data={options}
            error={field.state.meta.errors[0]?.message}
            onBlur={field.handleBlur}
          />
        )}
      </form.AppField>
      {contacts.isError ? (
        <ApiErrorAlert error={contacts.error} title={t(($) => $.alerts.loadErrorTitle)} />
      ) : null}
      <Select
        label={t(($) => $.automations.previewVersion)}
        value={version}
        data={[
          ...(automation.draft
            ? [{ value: 'draft', label: t(($) => $.automations.previewDraft) }]
            : []),
          ...(automation.live
            ? [{ value: 'live', label: t(($) => $.automations.previewLive) }]
            : []),
        ]}
        allowDeselect={false}
        disabled={preview.isPending}
        onChange={(value) => {
          if (isOneOf(pathPreviewVersions, value)) {
            form.reset({ contactId, ...assumptions(value) })
            preview.reset()
          }
        }}
      />
      {waitSteps.length > 0 || httpSteps.length > 0 || definition?.trigger.kind === 'event' ? (
        <Accordion>
          <Accordion.Item value="assumptions">
            <Accordion.Control>{t(($) => $.automations.previewAssumptions)}</Accordion.Control>
            <Accordion.Panel>
              <Stack>
                {definition?.trigger.kind === 'event' ? (
                  <form.AppField name="eventProperties">
                    {(field) => (
                      <field.TextareaField
                        label={t(($) => $.automations.previewEventProperties)}
                        disabled={preview.isPending}
                      />
                    )}
                  </form.AppField>
                ) : null}
                {waitSteps.map((step) => (
                  <form.AppField key={step.id} name={`waitOutcomes.${step.id}`}>
                    {(field) => (
                      <field.SelectOfField<PreviewWaitOutcome | undefined>
                        label={t(($) => $.automations.previewWaitOutcome, {
                          name: step.name,
                        })}
                        data={[
                          {
                            value: PreviewWaitOutcome.arrived,
                            label: t(($) => $.automations.pathArrived),
                          },
                          {
                            value: PreviewWaitOutcome.timed_out,
                            label: t(($) => $.automations.pathTimedOut),
                          },
                        ]}
                        allowDeselect={false}
                        disabled={preview.isPending}
                        toOption={(outcome) => outcome ?? PreviewWaitOutcome.timed_out}
                        fromOption={(picked) =>
                          picked === PreviewWaitOutcome.arrived
                            ? PreviewWaitOutcome.arrived
                            : PreviewWaitOutcome.timed_out
                        }
                      />
                    )}
                  </form.AppField>
                ))}
                {waitSteps
                  .filter(
                    (step) =>
                      step.awaits.kind === 'event' &&
                      waitOutcomes?.[step.id] === PreviewWaitOutcome.arrived,
                  )
                  .map(({ name }) => (
                    <form.AppField key={name} name={`awaitedSamples.${name}`}>
                      {(field) => (
                        <field.TextareaField
                          label={t(($) => $.automations.previewAwaitedSample, { name })}
                          disabled={preview.isPending}
                        />
                      )}
                    </form.AppField>
                  ))}
                {httpSteps.map(({ name }) => (
                  <form.AppField key={name} name={`httpSamples.${name}`}>
                    {(field) => (
                      <field.TextareaField
                        label={t(($) => $.automations.previewHttpSample, { name })}
                        disabled={preview.isPending}
                      />
                    )}
                  </form.AppField>
                ))}
              </Stack>
            </Accordion.Panel>
          </Accordion.Item>
        </Accordion>
      ) : null}
      <Group justify="flex-end">
        <Button
          disabled={contactId === null}
          loading={preview.isPending}
          onClick={() => void submitForm(form)}
        >
          {t(($) => $.automations.pathPreview)}
        </Button>
      </Group>
      {result ? <PreviewResult workspaceId={workspaceId} result={result} /> : null}
    </Stack>
  )
}

function PreviewResult({
  workspaceId,
  result,
}: {
  workspaceId: string
  result: PathPreviewResult
}) {
  const { t } = useTranslation()
  const { formatDateTime, formatZonedDateTime } = useFormat()
  return (
    <Stack>
      {result.nextOccurrence ? (
        <Text size="sm">
          {t(($) => $.automations.previewNextOccurrence, {
            at: formatDateTime(result.nextOccurrence),
          })}
        </Text>
      ) : null}
      {result.keyValue !== undefined ? (
        <Text size="sm">{t(($) => $.automations.timelineKey, { value: result.keyValue })}</Text>
      ) : null}
      <PathSteps
        steps={result.steps}
        details={(step) => (
          <>
            {step.httpHost ? <Text size="sm">{step.httpHost}</Text> : null}
            {step.send ? (
              <Stack gap={4}>
                <Text size="sm">
                  {compact([
                    step.send.verdict,
                    step.send.skippedReason && stepSkipReason(t, step.send.skippedReason),
                    step.send.holdReason,
                    step.send.deferralCause,
                    step.send.renderError,
                  ]).join(' · ')}
                </Text>
                {step.send.deferredUntil ? (
                  <Text size="sm">
                    {t(($) => $.automations.waitingUntil)}{' '}
                    {formatZonedDateTime(step.send.deferredUntil)}
                  </Text>
                ) : null}
                {step.send.subject ? (
                  <Text size="sm" variant="strong">
                    {step.send.subject}
                  </Text>
                ) : null}
                {step.send.text ? <CodeBlock>{step.send.text}</CodeBlock> : null}
                {step.send.imageUrl ? <CodeBlock>{step.send.imageUrl}</CodeBlock> : null}
                {step.send.buttons?.map((button) => (
                  <Text
                    size="sm"
                    key={JSON.stringify(button)}
                  >{`${button.label} · ${button.url}`}</Text>
                ))}
                {step.send.whatsapp ? (
                  <PathPreviewWhatsApp workspaceId={workspaceId} message={step.send.whatsapp} />
                ) : null}
                {step.send.html ? (
                  <Accordion>
                    <Accordion.Item value="html">
                      <Accordion.Control>
                        {t(($) => $.automations.previewRenderedHtml)}
                      </Accordion.Control>
                      <Accordion.Panel>
                        <CodeBlock>{step.send.html}</CodeBlock>
                      </Accordion.Panel>
                    </Accordion.Item>
                  </Accordion>
                ) : null}
              </Stack>
            ) : null}
            <StepEffects step={step} />
            {step.effectReason ? (
              <Text size="sm">{stepSkipReason(t, step.effectReason)}</Text>
            ) : null}
          </>
        )}
      />
    </Stack>
  )
}
