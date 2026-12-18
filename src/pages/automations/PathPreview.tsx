import { Accordion, Button, Group, Modal, Select, Stack, Text, Textarea } from '@mantine/core'
import { useDebouncedValue, useDisclosure } from '@mantine/hooks'
import { useSelector } from '@tanstack/react-form'
import { useQuery } from '@tanstack/react-query'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import type * as z from 'zod'

import { ApiErrorAlert } from '../../components/ApiErrorAlert.tsx'
import { CodeBlock } from '../../components/CodeBlock.tsx'
import { chosen } from '../../forms/chosen.ts'
import { refusedBy } from '../../forms/refusals.ts'
import type { Refused } from '../../forms/refusals.ts'
import { submitForm } from '../../forms/submitForm.ts'
import { useAppForm } from '../../forms/useAppForm.ts'
import {
  siteAutomationPathPreviewsPreviewMutation,
  siteContactsListOptions,
} from '../../generated/site/@tanstack/react-query.gen.ts'
import type {
  JsonObject,
  PathPreviewResult,
  PreviewWaitOutcomes,
  SiteAutomationResource,
} from '../../generated/site/types.gen.ts'
import { PreviewWaitOutcome } from '../../generated/site/types.gen.ts'
import {
  zJsonObject,
  zSiteAutomationPathPreviewsPreviewBody,
} from '../../generated/site/zod.gen.ts'
import { useFormat } from '../../hooks/useFormat.ts'
import { useResourceMutation } from '../../hooks/useResourceMutation.ts'
import { contactIdentifier } from '../../utils/contactName.ts'
import { allSteps, flowOf } from './definition.ts'
import { PathSteps } from './PathSteps.tsx'
import { StepEffects } from './StepEffects.tsx'

const previewSchema = zSiteAutomationPathPreviewsPreviewBody.extend({
  contactId: chosen(zSiteAutomationPathPreviewsPreviewBody.shape.contactId),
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
  const { t } = useTranslation()
  const [contactLabel, setContactLabel] = useState('')
  const [search, setSearch] = useState('')
  const [debouncedSearch] = useDebouncedValue(search, 250)
  const [waitOutcomes, setWaitOutcomes] = useState<PreviewWaitOutcomes>({})
  const [samples, setSamples] = useState<Record<string, string>>({})
  const [event, setEvent] = useState('')
  const [submitted, setSubmitted] = useState(false)
  const start: PreviewValues = { contactId: null, version: automation.draft ? 'draft' : 'live' }
  const form = useAppForm({
    defaultValues: start,
    validators: {
      onDynamic: previewSchema,
      onSubmitAsync: async ({ value, formApi }): Promise<Refused> => refusedBy(formApi, run(value)),
    },
  })
  const contactId = useSelector(form.store, (state) => state.values.contactId)
  const version = useSelector(form.store, (state) => state.values.version)
  const definition = version === 'draft' ? automation.draft : automation.live
  const steps = definition ? allSteps(flowOf(definition).path) : []
  const waitSteps = steps.filter((step) => step.kind === 'wait_for_event')
  const httpSteps = steps.filter((step) => step.kind === 'http')
  const contacts = useQuery(
    siteContactsListOptions({ path: { workspaceId }, query: { search: debouncedSearch } }),
  )
  const options = (contacts.data?.items ?? []).map((contact) => ({
    value: contact.id,
    label: contactIdentifier(contact) ?? contact.id,
  }))
  if (contactId && !options.some(({ value }) => value === contactId)) {
    options.push({ value: contactId, label: contactLabel })
  }
  const preview = useResourceMutation({
    mutation: siteAutomationPathPreviewsPreviewMutation(),
    invalidate: false,
    form,
    errorTitle: t(($) => $.automations.pathPreviewError),
  })
  const parsedEvent = parseObject(event)
  const parsedSamples = httpSteps.map(({ draft: { name } }) => ({
    name,
    parsed: parseObject(samples[name] ?? ''),
  }))
  const invalid = t(($) => $.automations.previewInvalidObject)
  async function run(values: PreviewValues) {
    if (values.contactId !== null) {
      await preview.mutateAsync({
        path: { workspaceId, id: automation.id },
        body: { ...values, contactId: values.contactId },
      })
    }
  }
  function submit() {
    setSubmitted(true)
    if (parsedEvent === null || parsedSamples.some(({ parsed }) => parsed === null)) {
      return
    }
    const httpSamples: Record<string, JsonObject> = {}
    for (const { name, parsed } of parsedSamples) {
      if (parsed) {
        httpSamples[name] = parsed
      }
    }
    form.setFieldValue('httpSamples', httpSamples)
    form.setFieldValue('waitOutcomes', waitOutcomes)
    form.setFieldValue('eventProperties', parsedEvent)
    void submitForm(form)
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
          form.setFieldValue('version', value === 'draft' ? 'draft' : 'live')
          setWaitOutcomes({})
          setSamples({})
          setEvent('')
          setSubmitted(false)
          preview.reset()
        }}
      />
      {waitSteps.length > 0 || httpSteps.length > 0 || definition?.trigger.kind === 'event' ? (
        <Accordion>
          <Accordion.Item value="assumptions">
            <Accordion.Control>{t(($) => $.automations.previewAssumptions)}</Accordion.Control>
            <Accordion.Panel>
              <Stack>
                {definition?.trigger.kind === 'event' ? (
                  <Textarea
                    label={t(($) => $.automations.previewEventProperties)}
                    value={event}
                    disabled={preview.isPending}
                    error={submitted && parsedEvent === null ? invalid : undefined}
                    onChange={(e) => setEvent(e.currentTarget.value)}
                  />
                ) : null}
                {waitSteps.map((step) => (
                  <Select
                    key={step.id}
                    label={t(($) => $.automations.previewWaitOutcome, { name: step.draft.name })}
                    data={[
                      {
                        value: PreviewWaitOutcome.ARRIVED,
                        label: t(($) => $.automations.pathArrived),
                      },
                      {
                        value: PreviewWaitOutcome.TIMED_OUT,
                        label: t(($) => $.automations.pathTimedOut),
                      },
                    ]}
                    allowDeselect={false}
                    disabled={preview.isPending}
                    value={waitOutcomes[step.id] ?? 'timed_out'}
                    onChange={(value) =>
                      setWaitOutcomes((current) => ({
                        ...current,
                        [step.id]: value === 'arrived' ? 'arrived' : 'timed_out',
                      }))
                    }
                  />
                ))}
                {parsedSamples.map(({ name, parsed }) => (
                  <Textarea
                    key={name}
                    label={t(($) => $.automations.previewHttpSample, { name })}
                    value={samples[name] ?? ''}
                    disabled={preview.isPending}
                    error={submitted && parsed === null ? invalid : undefined}
                    onChange={(e) => {
                      const value = e.currentTarget.value
                      setSamples((current) => ({ ...current, [name]: value }))
                    }}
                  />
                ))}
              </Stack>
            </Accordion.Panel>
          </Accordion.Item>
        </Accordion>
      ) : null}
      <Group justify="flex-end">
        <Button disabled={contactId === null} loading={preview.isPending} onClick={submit}>
          {t(($) => $.automations.pathPreview)}
        </Button>
      </Group>
      {result ? <PreviewResult result={result} /> : null}
    </Stack>
  )
}

function PreviewResult({ result }: { result: PathPreviewResult }) {
  const { t } = useTranslation()
  const { formatDateTime } = useFormat()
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
                  {[
                    step.send.verdict,
                    step.send.skippedReason,
                    step.send.holdReason,
                    step.send.deferralCause,
                    step.send.renderError,
                  ]
                    .filter(Boolean)
                    .join(' · ')}
                </Text>
                {step.send.deferredUntil ? (
                  <Text size="sm">
                    {t(($) => $.automations.waitingUntil)} {formatDateTime(step.send.deferredUntil)}
                  </Text>
                ) : null}
                {step.send.subject ? (
                  <Text size="sm" fw={500}>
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
            {step.effectReason ? <Text size="sm">{step.effectReason}</Text> : null}
          </>
        )}
      />
    </Stack>
  )
}

// A blank sample means no data was supplied. An invalid sample blocks the preview.
function parseObject(text: string): JsonObject | null | undefined {
  if (!text.trim()) {
    return undefined
  }
  try {
    const result = zJsonObject.safeParse(JSON.parse(text))
    return result.success ? result.data : null
  } catch {
    return null
  }
}
