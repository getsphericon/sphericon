import * as z from 'zod'

import {
  zApplyTagStepInput,
  zAutomationHttpHeader,
  zRemoveTagStepInput,
  zSigningSecret,
  zStepName,
  zWaitStepInput,
} from '../../generated/site/zod.gen.ts'
import { i18n } from '../../i18n.ts'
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
      secret: z.union([z.literal(''), zSigningSecret]),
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
} satisfies { [K in EditedKind]?: z.ZodType<unknown, StepDrafts[K]> }

// The kinds of Step whose panel has rules of its own here.
export type CheckedKind = keyof typeof stepSchemas
