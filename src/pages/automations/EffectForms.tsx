import { Select, Stack } from '@mantine/core'
import { useQuery } from '@tanstack/react-query'
import type { TFunction } from 'i18next'
import { useRef } from 'react'
import { useTranslation } from 'react-i18next'

import { MergeTagMenu } from '../../components/MergeTagMenu.tsx'
import { SetFieldLiteralInput } from '../../components/SetFieldLiteralInput.tsx'
import {
  siteAutomationsListOptions,
  siteCustomFieldsListOptions,
  siteTopicsListOptions,
} from '../../generated/site/@tanstack/react-query.gen.ts'
import type { SiteTopicResource } from '../../generated/site/types.gen.ts'
import {
  ChannelStateChannel,
  CustomFieldType,
  SendingSourceKind,
  SetFieldValueKind,
} from '../../generated/site/types.gen.ts'
import {
  zNotifyStepInput,
  zSiteAutomationsListQuery,
  zSiteTopicsListQuery,
} from '../../generated/site/zod.gen.ts'
import { useNotifyMembers } from '../../hooks/useNotifyMembers.ts'
import { Route as automationsEditRoute } from '../../routes/workspaces/$workspaceId/automations/$automationId/edit.tsx'
import { maxItemsOf, maxPageSize } from '../../utils/bounds.ts'
import {
  awaitedEvent,
  CONTACT_TAGS,
  EVENT,
  httpResponse,
  insertTag,
} from '../../utils/mergeTags.ts'
import type { BoundTags } from '../../utils/mergeTags.ts'
import { takesNarrowSource } from '../../utils/optOutChannels.ts'
import type { EditedStep } from './definition.ts'
import { stepSchemas } from './stepSchemas.ts'
import { usePanelForm } from './stepValidator.ts'

// The forms of the three Steps of ADR 0125 that act on the Contact or the flow without sending: Set
// field, Enroll and Notify. A Set field and a Notify are the forms of a Rule's Actions of the same
// name, over the Step's draft.

type StepOf<K extends EditedStep['kind']> = Extract<EditedStep, { kind: K }>

interface EffectFormProps<K extends EditedStep['kind']> {
  step: StepOf<K>
  // Every edit of the panel, as the Step with its new draft: the flow holds what is saved.
  onEdit: (step: StepOf<K>) => void
}

// An Enroll's panel: the Workspace's Automations, but this one, which a save refuses, and one whose
// live version has a date Trigger, which cannot be enrolled into (ADR 0126).
export function EnrollForm({ step, onEdit }: EffectFormProps<'enroll'>) {
  const { t } = useTranslation()
  const { workspaceId, automationId } = automationsEditRoute.useParams()
  const automations = useQuery(
    siteAutomationsListOptions({
      path: { workspaceId },
      query: { pageSize: maxPageSize(zSiteAutomationsListQuery) },
    }),
  )
  const form = usePanelForm({
    draft: step.draft,
    schema: stepSchemas.enroll,
    onEdit: (draft) => onEdit({ ...step, draft }),
  })
  const options = (automations.data?.items ?? [])
    .filter(({ id, live }) => id !== automationId && live?.trigger.kind !== 'date')
    .map(({ id, name }) => ({ value: id, label: name }))

  return (
    <form.AppField name="automationId">
      {(field) => (
        <field.SelectField
          label={t(($) => $.automations.enrollAutomationLabel)}
          description={t(($) => $.automations.enrollAutomationHint)}
          searchable
          allowDeselect={false}
          data={options}
        />
      )}
    </form.AppField>
  )
}

type Source = StepOf<'set_field'>['draft']['source']

const AWAITED_PREFIX = awaitedEvent('')
const HTTP_PREFIX = httpResponse('')

// The picker's value of a source as the draft holds it, and back: the Event is `event`, a Wait for
// event's Event `awaited.<name>` and an HTTP step's response `http.<name>`, as a message reads them
// (mergeTags.ts). A new source kind adds its pair here.
function sourceValue(source: Source): string {
  switch (source.kind) {
    case 'trigger':
      return EVENT
    case 'awaited':
      return awaitedEvent(source.name)
    case 'http':
      break
  }
  return httpResponse(source.name)
}

function sourceOf(value: string): Source | null {
  if (value === EVENT) {
    return { kind: 'trigger' }
  }
  if (value.startsWith(AWAITED_PREFIX)) {
    return { kind: 'awaited', name: value.slice(AWAITED_PREFIX.length) }
  }
  return value.startsWith(HTTP_PREFIX)
    ? { kind: 'http', name: value.slice(HTTP_PREFIX.length) }
    : null
}

// What the picker shows for a source's value: the same three kinds `sourceValue` and `sourceOf` read.
function sourceLabel(t: TFunction, value: string): string {
  const source = sourceOf(value)
  switch (source?.kind) {
    case 'trigger':
      return t(($) => $.automations.setField.sourceEvent)
    case 'awaited':
      return t(($) => $.automations.setField.sourceAwaited, { name: source.name })
    case undefined:
      return value
    case 'http':
      break
  }
  return t(($) => $.automations.setField.sourceHttp, { name: source.name })
}

// A Set field's panel: a Custom field of the catalogue, a literal fit for its type, a clear, or a
// property of a source (`bound.sources`, effectSources.ts). A write reads the draft of its own
// kind and ignores the others.
export function SetFieldForm({
  step,
  onEdit,
  bound,
}: EffectFormProps<'set_field'> & { bound: BoundTags }) {
  const { t } = useTranslation()
  const { workspaceId } = automationsEditRoute.useParams()
  const catalogue = useQuery(siteCustomFieldsListOptions({ path: { workspaceId } }))
  const form = usePanelForm({
    draft: step.draft,
    schema: stepSchemas.set_field,
    onEdit: (draft) => onEdit({ ...step, draft }),
  })
  const fields = catalogue.data?.items ?? []
  const sources = bound.sources.map((source) => ({ value: source, label: sourceLabel(t, source) }))

  return (
    <Stack>
      <form.AppField
        name="field"
        listeners={{
          // A value typed for the previous field's type is not the new one's.
          onChange: () => form.setFieldValue('literal', undefined),
        }}
      >
        {(field) => (
          <field.SelectField
            label={t(($) => $.automations.setField.fieldLabel)}
            description={t(($) => $.automations.setField.fieldHint)}
            searchable
            allowDeselect={false}
            data={fields.map((candidate) => ({ value: candidate.key, label: candidate.name }))}
          />
        )}
      </form.AppField>
      <form.AppField name="write">
        {(field) => (
          <field.SelectField
            label={t(($) => $.rules.setField.valueKindLabel)}
            allowDeselect={false}
            data={Object.values(SetFieldValueKind).map((kind) => ({
              value: kind,
              label: t(($) => $.rules.setField.valueKind[kind]),
            }))}
          />
        )}
      </form.AppField>
      <form.Subscribe selector={(state) => state.values}>
        {({ write, field }) => {
          const type: CustomFieldType | undefined = fields.find(
            (candidate) => candidate.key === field,
          )?.type
          if (write === SetFieldValueKind.LITERAL) {
            return (
              <form.AppField name="literal">
                {() => (
                  <SetFieldLiteralInput
                    type={type}
                    label={t(($) => $.rules.setField.literalLabel)}
                  />
                )}
              </form.AppField>
            )
          }
          if (write === SetFieldValueKind.PROPERTY) {
            return (
              <>
                <form.AppField name="source">
                  {(source) => (
                    <Select
                      label={t(($) => $.automations.setField.sourceLabel)}
                      allowDeselect={false}
                      data={sources}
                      value={sourceValue(source.state.value)}
                      onChange={(picked) => {
                        const chosen = picked === null ? null : sourceOf(picked)
                        if (chosen !== null) {
                          source.handleChange(chosen)
                        }
                      }}
                    />
                  )}
                </form.AppField>
                <form.AppField name="key">
                  {(key) => (
                    <key.TextField
                      label={t(($) => $.automations.setField.propertyKeyLabel)}
                      description={t(($) => $.automations.setField.propertyKeyHint)}
                    />
                  )}
                </form.AppField>
              </>
            )
          }
          return null
        }}
      </form.Subscribe>
    </Stack>
  )
}

// The most Members a Notify mails, as the contract declares it.
const MEMBERS_LIMIT = maxItemsOf(zNotifyStepInput.shape.membershipIds)

// A Notify's panel: the Workspace's Members (one who left shown as such, useNotifyMembers) and the
// text of the Notice, which binds the Contact's fields and the Events `bound` names, inserted at the
// caret.
export function NotifyForm({
  step,
  onEdit,
  bound,
}: EffectFormProps<'notify'> & { bound: BoundTags }) {
  const { t } = useTranslation()
  const form = usePanelForm({
    draft: step.draft,
    schema: stepSchemas.notify,
    onEdit: (draft) => onEdit({ ...step, draft }),
  })
  const members = useNotifyMembers(step.draft.membershipIds)
  const text = useRef<HTMLTextAreaElement>(null)

  return (
    <Stack>
      <form.AppField name="membershipIds">
        {(field) => (
          <field.MultiSelectField
            label={t(($) => $.automations.notify.membersLabel)}
            description={t(($) => $.automations.notify.membersHint)}
            searchable
            maxValues={MEMBERS_LIMIT}
            data={members}
          />
        )}
      </form.AppField>
      <form.AppField name="text">
        {(field) => (
          <Stack gap="xs">
            <field.TextareaField
              ref={text}
              label={t(($) => $.automations.notify.textLabel)}
              description={t(($) => $.automations.notify.textHint)}
              autosize
              minRows={3}
            />
            <MergeTagMenu
              tags={[...CONTACT_TAGS, ...bound.tags]}
              sources={bound.sources}
              onInsert={(tag) =>
                field.handleChange(insertTag(field.state.value, text.current, tag))
              }
            />
          </Stack>
        )}
      </form.AppField>
    </Stack>
  )
}

type Named = Pick<SiteTopicResource, 'id' | 'name'>

// A Record opt-out's panel (ADR 0277): the Channel whose Destination opts out and what the Contact
// leaves, as a Rule's Action has it. SMS and Telegram take `everything` alone, so only that is
// offered there; on email an Automation of the Workspace may be named, this one included, which ends
// the Enrollment. The list of each source hides the archived rows, so the archived ones are read
// too, marked, while its kind is selected: a saved Step may name one.
export function RecordOptOutForm({ step, onEdit }: EffectFormProps<'record_opt_out'>) {
  const { t } = useTranslation()
  const { workspaceId } = automationsEditRoute.useParams()
  const form = usePanelForm({
    draft: step.draft,
    schema: stepSchemas.record_opt_out,
    onEdit: (draft) => onEdit({ ...step, draft }),
  })
  const automationQuery = (archived: boolean) => ({
    ...siteAutomationsListOptions({
      path: { workspaceId },
      query: { pageSize: maxPageSize(zSiteAutomationsListQuery), archived },
    }),
    enabled: step.draft.sourceKind === SendingSourceKind.AUTOMATION,
  })
  const topicQuery = (archived: boolean) => ({
    ...siteTopicsListOptions({
      path: { workspaceId },
      query: { pageSize: maxPageSize(zSiteTopicsListQuery), archived },
    }),
    enabled: step.draft.sourceKind === SendingSourceKind.TOPIC,
  })
  const automations = useQuery(automationQuery(false))
  const oldAutomations = useQuery(automationQuery(true))
  const topics = useQuery(topicQuery(false))
  const oldTopics = useQuery(topicQuery(true))
  // The kept rows, then the archived ones marked, which a saved Step may still name.
  const named = (kept: Named[] = [], old: Named[] = []) => [
    ...kept.map(({ id, name }) => ({ value: id, label: name })),
    ...old.map(({ id, name }) => ({
      value: id,
      label: t(($) => $.conditions.archivedSender, { name }),
    })),
  ]
  const narrowSource = takesNarrowSource[step.draft.channel]
  // One name per value of the contract, so that a value it gains fails the type until it is named.
  const channelNames: Record<ChannelStateChannel, string> = {
    email: t(($) => $.rules.recordOptOut.channels.email),
    sms: t(($) => $.rules.recordOptOut.channels.sms),
    telegram: t(($) => $.rules.recordOptOut.channels.telegram),
  }
  const sourceNames: Record<SendingSourceKind, string> = {
    everything: t(($) => $.rules.recordOptOut.sources.everything),
    broadcasts: t(($) => $.rules.recordOptOut.sources.broadcasts),
    automation: t(($) => $.rules.recordOptOut.sources.automation),
    topic: t(($) => $.rules.recordOptOut.sources.topic),
  }

  return (
    <Stack>
      <form.AppField
        name="channel"
        listeners={{
          // Only email takes a source narrower than everything.
          onChange: ({ value }) => {
            if (!takesNarrowSource[value]) {
              form.setFieldValue('sourceKind', SendingSourceKind.EVERYTHING)
              form.setFieldValue('automationId', '')
              form.setFieldValue('topicId', '')
            }
          },
        }}
      >
        {(field) => (
          <field.SelectField
            label={t(($) => $.automations.recordOptOut.channelLabel)}
            allowDeselect={false}
            data={Object.values(ChannelStateChannel).map((value) => ({
              value,
              label: channelNames[value],
            }))}
          />
        )}
      </form.AppField>
      <form.AppField name="sourceKind">
        {(field) => (
          <field.SelectField
            label={t(($) => $.automations.recordOptOut.sourceLabel)}
            description={t(($) => $.automations.recordOptOut.sourceHint)}
            allowDeselect={false}
            data={Object.values(SendingSourceKind)
              .filter((value) => narrowSource || value === SendingSourceKind.EVERYTHING)
              .map((value) => ({ value, label: sourceNames[value] }))}
          />
        )}
      </form.AppField>
      {step.draft.sourceKind === SendingSourceKind.AUTOMATION ? (
        <form.AppField name="automationId">
          {(field) => (
            <field.SelectField
              label={t(($) => $.automations.enrollAutomationLabel)}
              searchable
              allowDeselect={false}
              data={named(automations.data?.items, oldAutomations.data?.items)}
            />
          )}
        </form.AppField>
      ) : null}
      {step.draft.sourceKind === SendingSourceKind.TOPIC ? (
        <form.AppField name="topicId">
          {(field) => (
            <field.SelectField
              label={t(($) => $.rules.recordOptOut.topicLabel)}
              searchable
              allowDeselect={false}
              data={named(topics.data?.items, oldTopics.data?.items)}
            />
          )}
        </form.AppField>
      ) : null}
    </Stack>
  )
}
