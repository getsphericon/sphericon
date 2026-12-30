import { Input, SegmentedControl, Stack, Text } from '@mantine/core'
import { useSelector } from '@tanstack/react-form'
import { useQuery } from '@tanstack/react-query'
import { useContext, useRef } from 'react'
import { useTranslation } from 'react-i18next'

import { PreviewTextField } from '../../components/EmailContentFields.tsx'
import { HttpHeaderFields } from '../../components/HttpHeaderFields.tsx'
import { MergeTagMenu } from '../../components/MergeTagMenu.tsx'
import { editorSendersOptions } from '../../components/sending-setup/senderSetup.ts'
import { SmsContentEditor } from '../../components/sms/SmsContentEditor.tsx'
import { TelegramContentEditor } from '../../components/telegram/TelegramContentEditor.tsx'
import { WhatsAppContentEditor } from '../../components/whatsapp/WhatsAppContentEditor.tsx'
import {
  HttpStepInput as zHttpStepInput,
  WaitStepInput as zWaitStepInput,
  WaitUntilMomentInput as zWaitUntilMomentInput,
} from '../../generated/site-orval/forms.ts'
import type { WaitUntilMomentInput } from '../../generated/site-orval/models.ts'
import { Route as workspaceRoute } from '../../routes/workspaces/$workspaceId/route.tsx'
import { boundsOf, maxItemsOf } from '../../utils/bounds.ts'
import { CONTACT_TAGS, insertTag } from '../../utils/mergeTags.ts'
import type { BoundTags } from '../../utils/mergeTags.ts'
import { isOneOf } from '../../utils/oneOf.ts'
import type { EditedKind, EditedStep } from './definition.ts'
import { EnrollForm, NotifyForm, RecordOptOutForm, SetFieldForm } from './EffectForms.tsx'
import type { EffectFormProps } from './EffectForms.tsx'
import { HttpDryRun } from './HttpStepControls.tsx'
import { IntegrationControl } from './IntegrationControl.tsx'
import { MessageControl } from './MessageControl.tsx'
import { DateOccurrenceForm, TimeOfDayForm } from './MomentForms.tsx'
import { stepSchemas } from './stepSchemas.ts'
import { PanelNode, usePanelForm } from './stepValidator.ts'

interface StepFormProps<K extends EditedKind> extends EffectFormProps<K> {
  bound: BoundTags
}

// An email step's panel holds its message, written in Email blocks (ADR 0218).
function EmailForm({ step, onEdit, bound }: StepFormProps<'email'>) {
  const { t } = useTranslation()
  const form = usePanelForm({ draft: step.draft, onEdit: (draft) => onEdit({ ...step, draft }) })

  return (
    <Stack>
      <form.AppField name="integrationId">
        {() => <IntegrationControl channel="email" />}
      </form.AppField>
      <form.AppField name="subject">
        {(field) => <field.TextField label={t(($) => $.automations.emailSubjectLabel)} />}
      </form.AppField>
      <PreviewTextField form={form} fields={{ previewText: 'previewText' }} />
      <MessageControl form={form} bound={bound} />
    </Stack>
  )
}

function TelegramForm({ step, onEdit, bound }: StepFormProps<'telegram'>) {
  const form = usePanelForm({ draft: step.draft, onEdit: (draft) => onEdit({ ...step, draft }) })

  return (
    <Stack>
      <form.AppField name="integrationId">
        {() => <IntegrationControl channel="telegram" />}
      </form.AppField>
      {/* An Automation's message also binds the Events its Enrollment began on and awaited. */}
      <TelegramContentEditor
        form={form}
        fields={{
          text: 'text',
          imageUrl: 'imageUrl',
          buttons: 'buttons',
          linkPreview: 'linkPreview',
          unsubscribeButton: 'unsubscribeButton',
        }}
        bound={bound}
      />
    </Stack>
  )
}

function SmsForm({ step, onEdit, bound }: StepFormProps<'sms'>) {
  const form = usePanelForm({ draft: step.draft, onEdit: (draft) => onEdit({ ...step, draft }) })

  return (
    <Stack>
      <form.AppField name="integrationId">
        {() => <IntegrationControl channel="sms" />}
      </form.AppField>
      {/* An Automation's message also binds the Events its Enrollment began on and awaited. */}
      <SmsContentEditor
        form={form}
        fields={{ text: 'text', linkTracking: 'linkTracking' }}
        bound={bound}
      />
    </Stack>
  )
}

// A WhatsApp step's message is a template of the number it sends through (ADR 0078), so it is written
// only once that number is known: the one the step names, or the Channel's default.
function WhatsAppForm({ step, onEdit, bound }: StepFormProps<'whatsapp'>) {
  const form = usePanelForm({ draft: step.draft, onEdit: (draft) => onEdit({ ...step, draft }) })
  const integrationId = useSelector(form.store, (state) => state.values.integrationId)
  const { workspaceId } = workspaceRoute.useParams()
  const senders = useQuery(editorSendersOptions(workspaceId)).data ?? []
  const selected = senders.find(
    ({ channel, id, isDefault }) =>
      channel === 'whatsapp' && (integrationId === null ? isDefault : id === integrationId),
  )

  return (
    <Stack>
      <form.AppField name="integrationId">
        {() => <IntegrationControl channel="whatsapp" />}
      </form.AppField>
      {selected ? (
        <WhatsAppContentEditor
          key={selected.id}
          form={form}
          fields="content"
          integrationId={selected.id}
          bound={bound}
        />
      ) : null}
    </Stack>
  )
}

// The most request headers an HTTP step carries, as the contract declares it.
const HEADERS_LIMIT = maxItemsOf(zHttpStepInput.shape.headers.unwrap())

// An HTTP step's form: its name, URL, headers as rows of name and value, body and signing secret
// (ADR 0161). The server never reads back the URL, a header's value or the secret: they read blank,
// and a stored step keeps the stored one of each it leaves blank. The body has a dry run and the
// merge tags it binds, inserted at the caret. Its name, which later Steps read its response by, is
// fixed once it is saved.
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
        <Text size="sm" variant="strong">
          {t(($) => $.automations.httpHeadersLabel)}
        </Text>
        <HttpHeaderFields
          form={form}
          fields={{ headers: 'headers' }}
          stored={stored}
          limit={HEADERS_LIMIT}
        />
      </Stack>
      {/* A merge tag goes into the body at the caret of its textarea, which `body` refs. */}
      <form.AppField name="body">
        {(field) => (
          <>
            <Stack gap="xs">
              <field.TextareaField
                ref={body}
                label={t(($) => $.automations.httpBodyLabel)}
                description={t(($) => $.automations.httpBodyHint, {
                  mergeTag: '{{ first_name }}',
                })}
                autosize
                minRows={6}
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
      </form.AppField>
      <form.AppField name="secret">
        {(field) => (
          <field.PasswordField
            label={t(($) => $.automations.httpSecretLabel)}
            autoComplete="new-password"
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
const WAIT_UNTIL_FORMS = zWaitUntilMomentInput.options.flatMap(
  (option) => option.shape.form.options,
)

// A Wait until's panel (ADR 0126): the form it waits on, a time of day or a date the Contact
// holds, and that form's own fields. The date form is the date Trigger's. Switching the form keeps
// what the other one holds.
function WaitUntilForm({ step, onEdit }: StepFormProps<'wait_until'>) {
  const { t } = useTranslation()
  const { draft } = step
  const { edited } = useContext(PanelNode)
  // Its controls are no form's: each writes its part of the draft into the flow as it changes, as the
  // Trigger's do.
  const edit = (patch: Partial<typeof draft>) => onEdit({ ...step, draft: { ...draft, ...patch } })
  const forms: Record<WaitUntilMomentInput['form'], string> = {
    time_of_day: t(($) => $.automations.waitUntilForm.time_of_day),
    date: t(($) => $.automations.waitUntilForm.date),
  }

  return (
    <Stack>
      <Input.Wrapper withBlockChildren label={t(($) => $.automations.waitUntilFormLabel)}>
        <SegmentedControl
          display="flex"
          data={WAIT_UNTIL_FORMS.map((form) => ({ value: form, label: forms[form] }))}
          value={draft.form}
          onChange={(picked) => {
            if (isOneOf(WAIT_UNTIL_FORMS, picked)) {
              // The other form shows other fields: what was refused of this one is no more.
              edited(null)
              edit({ form: picked })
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
    case 'whatsapp':
      return <WhatsAppForm step={step} {...props} />
    case 'http':
      return <HttpForm step={step} storedName={storedName} {...props} />
    case 'wait':
      return <WaitForm step={step} {...props} />
    case 'wait_until':
      return <WaitUntilForm step={step} {...props} />
    case 'enroll':
      return <EnrollForm step={step} onEdit={onEdit} />
    case 'set_field':
      return <SetFieldForm step={step} {...props} />
    case 'notify':
      return <NotifyForm step={step} {...props} />
    case 'record_opt_out':
      return <RecordOptOutForm step={step} onEdit={onEdit} />
    case 'apply_tag':
    case 'remove_tag':
      return <TagForm step={step} {...props} />
  }
  throw new Error('Unknown editable Step kind')
}
