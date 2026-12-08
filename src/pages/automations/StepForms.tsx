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
} from '@mantine/core'
import { IconTrash } from '@tabler/icons-react'
import { useSuspenseQuery } from '@tanstack/react-query'
import { useRef } from 'react'
import { useTranslation } from 'react-i18next'

import { PreviewTextField } from '../../components/EmailContentFields.tsx'
import { MergeTagMenu } from '../../components/MergeTagMenu.tsx'
import { QueryBoundary } from '../../components/QueryBoundary.tsx'
import { BlockSkeleton } from '../../components/Skeletons.tsx'
import { SmsContentEditor } from '../../components/sms/SmsContentEditor.tsx'
import { TelegramContentEditor } from '../../components/telegram/TelegramContentEditor.tsx'
import { blurOf, shownError } from '../../forms/fieldState.ts'
import { useAppForm } from '../../forms/useAppForm.ts'
import { siteBrandKitGetOptions } from '../../generated/site/@tanstack/react-query.gen.ts'
import type {
  BrandKitResource,
  MessageStyle,
  WaitUntilMomentInput,
} from '../../generated/site/types.gen.ts'
import {
  zHttpStepInput,
  zWaitStepInput,
  zWaitUntilMomentInput,
} from '../../generated/site/zod.gen.ts'
import { Route as workspaceRoute } from '../../routes/workspaces/$workspaceId/route.tsx'
import { boundsOf, maxItemsOf } from '../../utils/bounds.ts'
import { CONTACT_TAGS, insertTag } from '../../utils/mergeTags.ts'
import type { BoundTags } from '../../utils/mergeTags.ts'
import type { EditedKind, EditedStep } from './definition.ts'
import { HttpDryRun } from './HttpStepControls.tsx'
import { IntegrationControl } from './IntegrationControl.tsx'
import { MessageControl } from './MessageControl.tsx'
import type { EmailStepValues } from './MessageControl.tsx'
import { DateOccurrenceForm, TimeOfDayForm } from './MomentForms.tsx'
import { stepSchemas } from './stepSchemas.ts'
import { usePanelForm } from './stepValidator.ts'

type StepOf<K extends EditedKind> = Extract<EditedStep, { kind: K }>

interface StepFormProps<K extends EditedKind> {
  step: StepOf<K>
  // Every edit of the panel, as the Step with its new draft: the flow holds what is saved.
  onEdit: (step: StepOf<K>) => void
  bound: BoundTags
}

// A send Step's panel has no rule of its own to check: its message is the content editors'
// (Broadcasts edit theirs alike) and the server checks it. So a Telegram or SMS panel is no form:
// each control writes its part of the draft into the flow as it changes, as the Trigger's controls
// do, through draftEdit. An email's message is the shared fields of a form (EmailContentFields), so
// its panel is that form, with no rule of its own either.
function draftEdit<S extends { draft: object }>(step: S, onEdit: (step: S) => void) {
  return (patch: Partial<S['draft']>) => onEdit({ ...step, draft: { ...step.draft, ...patch } })
}

// An email step's panel holds its message, written in Email blocks (ADR 0218): it is one form, whose
// every change goes back to the flow as the step's draft. A new step has no style yet: its panel
// gives it the Brand kit's, which the step takes once its form first changes (a step saved before
// takes the Brand kit's on the server alike).
function EmailForm(props: StepFormProps<'email'>) {
  const { t } = useTranslation()
  const { style } = props.step.draft
  if (style !== null) {
    return <EmailPanel {...props} messageStyle={style} />
  }
  return (
    <QueryBoundary
      fallback={<BlockSkeleton />}
      errorTitle={t(($) => $.alerts.brandKitLoadErrorTitle)}
    >
      <BrandedEmailPanel {...props} />
    </QueryBoundary>
  )
}

// The panel of a new email step, in the Brand kit's style.
function BrandedEmailPanel(props: StepFormProps<'email'>) {
  const { workspaceId } = workspaceRoute.useParams()
  const { data: kit } = useSuspenseQuery(siteBrandKitGetOptions({ path: { workspaceId } }))
  return <EmailPanel {...props} messageStyle={brandStyle(kit)} />
}

// The style a message starts with: the Brand kit's (ADR 0218).
function brandStyle(kit: BrandKitResource): MessageStyle {
  const { backgroundColor, textColor, accentColor, buttonTextColor, headingFont, bodyFont } = kit
  return {
    backgroundColor,
    textColor,
    accentColor,
    buttonTextColor,
    headingFont,
    bodyFont,
    buttonRadius: kit.buttonRadius,
  }
}

function EmailPanel({
  step,
  onEdit,
  bound,
  messageStyle,
}: StepFormProps<'email'> & { messageStyle: MessageStyle }) {
  const { t } = useTranslation()
  const defaultValues: EmailStepValues = { ...step.draft, style: messageStyle }
  const form = useAppForm({
    defaultValues,
    listeners: { onChange: ({ formApi }) => onEdit({ ...step, draft: formApi.state.values }) },
  })

  return (
    <Stack>
      <form.Field name="integrationId">
        {(field) => (
          <IntegrationControl
            channel="email"
            value={field.state.value}
            onChange={(integrationId) => field.handleChange(integrationId)}
          />
        )}
      </form.Field>
      <form.AppField name="subject">
        {(field) => <field.TextField label={t(($) => $.automations.emailSubjectLabel)} />}
      </form.AppField>
      <PreviewTextField form={form} fields={{ previewText: 'previewText' }} />
      <MessageControl form={form} bound={bound} />
    </Stack>
  )
}

function TelegramForm({ step, onEdit, bound }: StepFormProps<'telegram'>) {
  const { draft } = step
  const edit = draftEdit(step, onEdit)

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
  const edit = draftEdit(step, onEdit)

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
  bound,
  storedName,
}: StepFormProps<'http'> & { storedName: string | undefined }) {
  const { t } = useTranslation()
  const form = usePanelForm({
    draft: step.draft,
    schema: stepSchemas.http,
    onEdit: (draft) => onEdit({ ...step, draft }),
  })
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
                onBlur={blurOf(field)}
                error={shownError(field.state.meta)}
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

function WaitForm({ step, onEdit }: StepFormProps<'wait'>) {
  const { t } = useTranslation()
  const form = usePanelForm({
    draft: step.draft,
    schema: stepSchemas.wait,
    onEdit: (draft) => onEdit({ ...step, draft }),
  })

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

function TagForm({ step, onEdit }: StepFormProps<'apply_tag' | 'remove_tag'>) {
  const { t } = useTranslation()
  const form = usePanelForm({
    draft: step.draft,
    schema: stepSchemas[step.kind],
    onEdit: (draft) => onEdit({ ...step, draft }),
  })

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
function WaitUntilForm({ step, onEdit }: StepFormProps<'wait_until'>) {
  const { t } = useTranslation()
  const { draft } = step
  const edit = draftEdit(step, onEdit)
  const forms: Record<WaitUntilMomentInput['form'], string> = {
    time_of_day: t(($) => $.automations.waitUntilForm.time_of_day),
    date: t(($) => $.automations.waitUntilForm.date),
  }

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
              edit({ form })
            }
          }}
        />
      </Input.Wrapper>
      {draft.form === 'date' ? (
        <DateOccurrenceForm key="date" value={draft.date} onChange={(date) => edit({ date })} />
      ) : (
        <TimeOfDayForm
          key="time_of_day"
          value={draft.timeOfDay}
          onChange={(timeOfDay) => edit({ timeOfDay })}
        />
      )}
    </Stack>
  )
}

// StepForm is the form of the Step's kind, which the side panel shows for the selected Step.
export function StepForm({
  step,
  onEdit,
  bound,
  storedName,
}: {
  step: EditedStep
  onEdit: (step: EditedStep) => void
  bound: BoundTags
  // The name stored under the Step's id, fixed (an HTTP step's, ADR 0161); undefined for none.
  storedName: string | undefined
}) {
  const props = { onEdit, bound }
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
      return <WaitUntilForm step={step} {...props} />
    case 'apply_tag':
    case 'remove_tag':
    default:
      return <TagForm step={step} {...props} />
  }
}
