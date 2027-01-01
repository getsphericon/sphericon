import * as z from 'zod'

import {
  ApplyTagStepInput as zApplyTagStepInput,
  AutomationHttpHeader as zAutomationHttpHeader,
  NotifyStepInput as zNotifyStepInput,
  RemoveTagStepInput as zRemoveTagStepInput,
  SigningSecret as zSigningSecret,
  StepPropertySourceInput as zStepPropertySourceInput,
  StepName as zStepName,
  WaitStepInput as zWaitStepInput,
} from '../../generated/site-orval/forms.ts'
import {
  ChannelStateChannel,
  SendingSourceKind,
  SetFieldValueKind,
} from '../../generated/site-orval/models.ts'
import { i18n } from '../../i18n.ts'
import { takesNarrowSource } from '../../utils/optOutChannels.ts'
import type { EditedKind, StepDrafts } from './definition.ts'

// The rules each Step's form checks over the draft the form holds, as it changes and before a Save
// (ADR 0205): what the contract refuses, said under the field before the server says it. A send
// Step's panel has none (StepForms.tsx), and a Wait until's are its moment's (momentRules.ts).

export const stepSchemas = {
  // A stored step keeps its URL when the field is left empty; a new one needs one. An empty secret
  // keeps the stored one, or sets none. Its name is the form later Steps read its response by.
  http: z
    .object({
      stored: z.boolean(),
      name: z.string(),
      url: z.string(),
      headers: z.array(zAutomationHttpHeader),
      body: z.string(),
      secret: z.string(),
    })
    .superRefine((draft, context) => {
      // An empty input is a missing value: the zod error map (src/i18n.ts) says so.
      if (draft.name === '') {
        context.addIssue({ code: 'custom', path: ['name'], input: '' })
      } else if (!zStepName.safeParse(draft.name).success) {
        context.addIssue({
          code: 'custom',
          path: ['name'],
          message: i18n.t(($) => $.automations.httpNameFormat),
        })
      }
      // Worded here: the generated format is named `password`, so zod would say "Invalid password".
      if (draft.secret !== '' && !zSigningSecret.safeParse(draft.secret).success) {
        context.addIssue({
          code: 'custom',
          path: ['secret'],
          message: i18n.t(($) => $.automations.httpSecretFormat),
        })
      }
      if (!draft.stored && draft.url.trim() === '') {
        context.addIssue({ code: 'custom', path: ['url'], input: '' })
      }
    }),
  // A Wait's and a tag Step's rules are the contract's fields as generated; the Wait's blank input
  // is null (a NumberInput's blank, ADR 0206), which the field refuses as missing. A tag blank once
  // trimmed is the server's to refuse (ADR 0206): its refusal lands on the node.
  wait: z.object({ seconds: z.union([z.null(), z.number()]).pipe(zWaitStepInput.shape.seconds) }),
  apply_tag: zApplyTagStepInput.pick({ tag: true }),
  remove_tag: zRemoveTagStepInput.pick({ tag: true }),
  // An Enroll needs its Automation; the server refuses this Automation itself and one the Workspace
  // does not have, which a picker never offers.
  enroll: z.object({ automationId: z.string().min(1) }),
  // A Set field needs its Custom field, and what its kind of write needs: a value, or an Event
  // property's key. The server checks the value against the field's type (ADR 0206).
  set_field: z
    .object({
      field: z.string(),
      write: z.enum(SetFieldValueKind),
      literal: z.unknown(),
      source: zStepPropertySourceInput,
      key: z.string(),
    })
    .superRefine((draft, context) => {
      if (draft.field === '') {
        context.addIssue({ code: 'custom', path: ['field'], input: '' })
      }
      if (draft.write === 'literal' && (draft.literal === undefined || draft.literal === '')) {
        context.addIssue({ code: 'custom', path: ['literal'], input: '' })
      }
      if (draft.write === 'property' && draft.key.trim() === '') {
        context.addIssue({ code: 'custom', path: ['key'], input: '' })
      }
    }),
  // A Notify names one to ten Members and a text of at most 1,000 characters, as the contract has it.
  notify: zNotifyStepInput.pick({ membershipIds: true, text: true }),
  // A Record opt-out names its Automation or Topic when it leaves one, and only email takes a source narrower
  // than everything, as the contract has it (the server checks the Automation is the Workspace's).
  record_opt_out: z
    .object({
      channel: z.enum(ChannelStateChannel),
      sourceKind: z.enum(SendingSourceKind),
      automationId: z.string(),
      topicId: z.string(),
    })
    .superRefine((draft, context) => {
      if (draft.sourceKind === 'automation' && draft.automationId === '') {
        context.addIssue({ code: 'custom', path: ['automationId'], input: '' })
      }
      if (draft.sourceKind === 'topic' && draft.topicId === '') {
        context.addIssue({ code: 'custom', path: ['topicId'], input: '' })
      }
      if (!takesNarrowSource[draft.channel] && draft.sourceKind !== SendingSourceKind.everything) {
        context.addIssue({
          code: 'custom',
          path: ['sourceKind'],
          message: i18n.t(($) => $.automations.recordOptOut.everythingOnly),
        })
      }
    }),
} satisfies { [K in EditedKind]?: z.ZodType<unknown, StepDrafts[K]> }

// The kinds of Step whose panel has rules of its own here.
export type CheckedKind = keyof typeof stepSchemas
