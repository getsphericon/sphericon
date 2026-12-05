import {
  ActionIcon,
  Button,
  Fieldset,
  Group,
  Input,
  SegmentedControl,
  Stack,
  Text,
  Textarea,
  TextInput,
} from '@mantine/core'
import { IconTrash } from '@tabler/icons-react'
import { useSelector } from '@tanstack/react-form'
import { useRef } from 'react'
import { useTranslation } from 'react-i18next'

import { MergeTagMenu } from '../../components/MergeTagMenu.tsx'
import { SmsContentEditor } from '../../components/sms/SmsContentEditor.tsx'
import { TelegramContentEditor } from '../../components/telegram/TelegramContentEditor.tsx'
import { shownError } from '../../forms/fieldState.ts'
import { useAppForm } from '../../forms/useAppForm.ts'
import type { WaitUntilMomentInput } from '../../generated/site/types.gen.ts'
import {
  zHttpStepInput,
  zWaitStepInput,
  zWaitUntilMomentInput,
} from '../../generated/site/zod.gen.ts'
import { boundsOf, maxItemsOf } from '../../utils/bounds.ts'
import { CONTACT_TAGS, insertTag } from '../../utils/mergeTags.ts'
import type { BoundTags } from '../../utils/mergeTags.ts'
import type { EditedKind, EditedStep } from './definition.ts'
import { HttpDryRun } from './HttpStepControls.tsx'
import { IntegrationControl } from './IntegrationControl.tsx'
import { MessageControl } from './MessageControl.tsx'
import { DateOccurrenceForm, TimeOfDayForm } from './MomentForms.tsx'
import { stepSchemas } from './stepSchemas.ts'
import { panelListeners, useValidator } from './stepValidator.ts'
import type { StepValidator } from './stepValidator.ts'

type StepOf<K extends EditedKind> = Extract<EditedStep, { kind: K }>

interface StepFormProps<K extends EditedKind> {
  step: StepOf<K>
  // Every edit of the panel, as the Step with its new draft: the flow holds what is saved.
  onEdit: (step: StepOf<K>) => void
  validatorRef: StepValidator
  bound: BoundTags
  // The Step was checked (on blur or on Save): its form opens with its errors shown.
  checked: boolean
}

// What a Step whose node shows its errors on blur is also given: what marks it checked.
interface CheckedProps {
  onChecked: () => void
}

// A send Step's panel has no rule of its own to check: its message is the content editors'
// (Broadcasts edit theirs alike) and the server checks it. So it is no form: each control writes
// its part of the draft into the flow as it changes, as the Trigger's controls do.

function EmailForm({ step, onEdit, bound }: StepFormProps<'email'>) {
  const { t } = useTranslation()
  const { draft } = step
  const edit = (patch: Partial<typeof draft>) => onEdit({ ...step, draft: { ...draft, ...patch } })

  return (
    <Stack>
      <IntegrationControl
        channel="email"
        value={draft.integrationId}
        onChange={(integrationId) => edit({ integrationId })}
      />
      <TextInput
        label={t(($) => $.automations.emailSubjectLabel)}
        value={draft.subject}
        onChange={(event) => edit({ subject: event.currentTarget.value })}
      />
      <MessageControl
        doc={draft.doc}
        body={draft.body}
        bound={bound}
        onChange={({ doc, body }) => edit({ doc, body })}
      />
    </Stack>
  )
}

function TelegramForm({ step, onEdit, bound }: StepFormProps<'telegram'>) {
  const { draft } = step
  const edit = (patch: Partial<typeof draft>) => onEdit({ ...step, draft: { ...draft, ...patch } })

  return (
    <Stack>
      <IntegrationControl
        channel="telegram"
        value={draft.integrationId}
        onChange={(integrationId) => edit({ integrationId })}
      />
      {/* An Automation's message also binds the Events its Enrollment began on and awaited. */}
      <TelegramContentEditor bound={bound} value={draft} onChange={(content) => edit(content)} />
    </Stack>
  )
}

function SmsForm({ step, onEdit, bound }: StepFormProps<'sms'>) {
  const { draft } = step
  const edit = (patch: Partial<typeof draft>) => onEdit({ ...step, draft: { ...draft, ...patch } })

  return (
    <Stack>
      <IntegrationControl
        channel="sms"
        value={draft.integrationId}
        onChange={(integrationId) => edit({ integrationId })}
      />
      {/* An Automation's message also binds the Events its Enrollment began on and awaited. */}
      <SmsContentEditor
        bound={bound}
        value={draft}
        onChange={({ text, linkTracking }) => edit({ text, linkTracking })}
      />
    </Stack>
  )
}

// The most request headers an HTTP step carries, as the contract declares it.
const HEADERS_LIMIT = maxItemsOf(zHttpStepInput.shape.headers.unwrap())

// An HTTP step's form: its name, URL, headers as rows of name and value, body and signing secret
// (ADR 0161). The server never reads back the URL, a header's value or the secret: they read blank,
// and a stored step keeps the stored one of each it leaves blank. A header's value is a secret (an
// API key, a bearer token), so it is masked. The body has a dry run and the merge tags it binds,
// inserted at the caret. Its name, which later Steps read its response by, is fixed once it is
// saved.
export function HttpForm({
  step,
  onEdit,
  validatorRef,
  bound,
  checked,
  storedName,
}: StepFormProps<'http'> & { storedName: string | undefined }) {
  const { t } = useTranslation()
  const form = useAppForm({
    defaultValues: step.draft,
    validators: { onChange: stepSchemas.http },
    listeners: panelListeners((draft: typeof step.draft) => onEdit({ ...step, draft }), checked),
  })
  useValidator(form, validatorRef)
  const submitted = useSelector(form.store, (state) => state.submissionAttempts > 0)
  const body = useRef<HTMLTextAreaElement>(null)
  const { stored } = step.draft

  return (
    <Stack>
      <form.AppField name="name">
        {(field) => {
          // A name typed while the first Save was pending is no stored one: it stays editable.
          const locked = storedName !== undefined && field.state.value === storedName
          return (
            <field.TextField
              label={t(($) => $.automations.httpNameLabel)}
              description={
                locked
                  ? t(($) => $.automations.httpNameLocked)
                  : t(($) => $.automations.httpNameHint)
              }
              disabled={locked}
            />
          )
        }}
      </form.AppField>
      <form.AppField name="url">
        {(field) => (
          <field.TextField
            label={t(($) => $.automations.httpUrlLabel)}
            placeholder={t(($) => $.automations.httpUrlHint)}
          />
        )}
      </form.AppField>
      <Stack gap={4}>
        <Text size="sm" fw={500}>
          {t(($) => $.automations.httpHeadersLabel)}
        </Text>
        <form.AppField name="headers" mode="array">
          {(headers) => (
            <Stack gap="xs">
              {headers.state.value.map(({ value }, row) => (
                // A row is a fieldset named by its place, so its fields and its Remove are told
                // apart from the other rows'.
                <Fieldset
                  // oxlint-disable-next-line react/no-array-index-key -- a header's fields are named by its place in the form (`headers[0].name`), and the contract's headers carry no id
                  key={row}
                  variant="unstyled"
                  m={0}
                  aria-label={t(($) => $.httpHeaders.rowNumbered, { number: row + 1 })}
                >
                  <Group align="flex-end" wrap="nowrap">
                    <form.AppField name={`headers[${row}].name`}>
                      {(field) => <field.TextField label={t(($) => $.httpHeaders.nameLabel)} />}
                    </form.AppField>
                    <form.AppField name={`headers[${row}].value`}>
                      {(field) => (
                        <field.PasswordField
                          label={t(($) => $.httpHeaders.valueLabel)}
                          description={
                            stored && value === '' ? t(($) => $.httpHeaders.keepHint) : undefined
                          }
                        />
                      )}
                    </form.AppField>
                    <ActionIcon
                      variant="subtle"
                      color="red"
                      aria-label={t(($) => $.httpHeaders.remove)}
                      onClick={() => headers.removeValue(row)}
                    >
                      <IconTrash size={16} />
                    </ActionIcon>
                  </Group>
                </Fieldset>
              ))}
              {headers.state.value.length < HEADERS_LIMIT ? (
                <Group>
                  <Button
                    variant="light"
                    size="compact-sm"
                    onClick={() => headers.pushValue({ name: '', value: '' })}
                  >
                    {t(($) => $.httpHeaders.add)}
                  </Button>
                </Group>
              ) : null}
              <headers.ErrorText />
            </Stack>
          )}
        </form.AppField>
      </Stack>
      {/* The body is Mantine's Textarea under the field itself: a merge tag goes in at its caret,
          which the bound field does not expose. */}
      <form.Field name="body">
        {(field) => (
          <>
            <Stack gap="xs">
              <Textarea
                ref={body}
                label={t(($) => $.automations.httpBodyLabel)}
                description={t(($) => $.automations.httpBodyHint, {
                  mergeTag: '{{ first_name }}',
                })}
                autosize
                minRows={6}
                name={field.name}
                value={field.state.value}
                onChange={(event) => field.handleChange(event.currentTarget.value)}
                onBlur={field.handleBlur}
                error={shownError(field.state.meta, submitted)}
              />
              <MergeTagMenu
                tags={[...CONTACT_TAGS, ...bound.tags]}
                sources={bound.sources}
                onInsert={(tag) =>
                  field.handleChange(insertTag(field.state.value, body.current, tag))
                }
              />
            </Stack>
            <HttpDryRun body={field.state.value} />
          </>
        )}
      </form.Field>
      <form.AppField name="secret">
        {(field) => (
          <field.TextField
            label={t(($) => $.automations.httpSecretLabel)}
            description={t(($) => $.automations.httpSecretHint)}
          />
        )}
      </form.AppField>
    </Stack>
  )
}

// The range of a Wait's delay, as the contract bounds it.
const WAIT_SECONDS = boundsOf(zWaitStepInput.shape.seconds)

function WaitForm({ step, onEdit, validatorRef, checked }: StepFormProps<'wait'>) {
  const { t } = useTranslation()
  const form = useAppForm({
    defaultValues: step.draft,
    validators: { onChange: stepSchemas.wait },
    listeners: panelListeners((draft: typeof step.draft) => onEdit({ ...step, draft }), checked),
  })
  useValidator(form, validatorRef)

  return (
    <form.AppField name="seconds">
      {(field) => (
        <field.NumberField
          label={t(($) => $.automations.waitSecondsLabel)}
          min={WAIT_SECONDS.min}
          allowDecimal={false}
          allowNegative={false}
        />
      )}
    </form.AppField>
  )
}

function TagForm({
  step,
  onEdit,
  validatorRef,
  checked,
}: StepFormProps<'apply_tag' | 'remove_tag'>) {
  const { t } = useTranslation()
  const form = useAppForm({
    defaultValues: step.draft,
    validators: { onChange: stepSchemas[step.kind] },
    listeners: panelListeners((draft: typeof step.draft) => onEdit({ ...step, draft }), checked),
  })
  useValidator(form, validatorRef)

  return (
    <form.AppField name="tag">
      {(field) => <field.TextField label={t(($) => $.automations.tagNameLabel)} />}
    </form.AppField>
  )
}

// The forms a Wait until waits on, in the contract's order.
const WAIT_UNTIL_FORMS = zWaitUntilMomentInput.options.map((option) => option.shape.form.value)

// A Wait until's panel (ADR 0126): the form it waits on, a time of day or a date the Contact
// holds, and that form's own fields. The date form is the date Trigger's. Switching the form keeps
// what the other one holds.
function WaitUntilForm({
  step,
  onEdit,
  validatorRef,
  checked,
  onChecked,
}: StepFormProps<'wait_until'> & CheckedProps) {
  const { t } = useTranslation()
  const { draft } = step
  const forms: Record<WaitUntilMomentInput['form'], string> = {
    time_of_day: t(($) => $.automations.waitUntilForm.time_of_day),
    date: t(($) => $.automations.waitUntilForm.date),
  }
  const moment = { validatorRef, checked, onChecked }

  return (
    <Stack>
      <Input.Wrapper label={t(($) => $.automations.waitUntilFormLabel)}>
        <SegmentedControl
          display="flex"
          data={WAIT_UNTIL_FORMS.map((form) => ({ value: form, label: forms[form] }))}
          value={draft.form}
          onChange={(picked) => {
            const form = WAIT_UNTIL_FORMS.find((candidate) => candidate === picked)
            if (form !== undefined) {
              onEdit({ ...step, draft: { ...draft, form } })
            }
          }}
        />
      </Input.Wrapper>
      {draft.form === 'date' ? (
        <DateOccurrenceForm
          key="date"
          value={draft.date}
          onChange={(date) => onEdit({ ...step, draft: { ...draft, date } })}
          {...moment}
        />
      ) : (
        <TimeOfDayForm
          key="time_of_day"
          value={draft.timeOfDay}
          onChange={(timeOfDay) => onEdit({ ...step, draft: { ...draft, timeOfDay } })}
          {...moment}
        />
      )}
    </Stack>
  )
}

// StepForm is the form of the Step's kind, which the side panel shows for the selected Step.
export function StepForm({
  step,
  onEdit,
  validatorRef,
  checked,
  onChecked,
  bound,
  storedName,
}: {
  step: EditedStep
  onEdit: (step: EditedStep) => void
  validatorRef: StepValidator
  bound: BoundTags
  // The name stored under the Step's id, fixed (an HTTP step's, ADR 0161); undefined for none.
  storedName: string | undefined
  checked: boolean
} & CheckedProps) {
  const props = { onEdit, validatorRef, bound, checked }
  switch (step.kind) {
    case 'email':
      return <EmailForm step={step} {...props} />
    case 'telegram':
      return <TelegramForm step={step} {...props} />
    case 'sms':
      return <SmsForm step={step} {...props} />
    case 'http':
      return <HttpForm step={step} storedName={storedName} {...props} />
    case 'wait':
      return <WaitForm step={step} {...props} />
    case 'wait_until':
      return <WaitUntilForm step={step} onChecked={onChecked} {...props} />
    case 'apply_tag':
    case 'remove_tag':
    default:
      return <TagForm step={step} {...props} />
  }
}
