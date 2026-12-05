import * as z from 'zod'

import { zAutomationHttpHeader, zSigningSecret, zStepName } from '../../generated/site/zod.gen.ts'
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
  wait: z.object({ seconds: z.union([z.null(), z.number()]).pipe(z.int().min(1)) }),
  apply_tag: z.object({ tag: z.string().trim().min(1) }),
  remove_tag: z.object({ tag: z.string().trim().min(1) }),
} satisfies { [K in EditedKind]?: z.ZodType<unknown, StepDrafts[K]> }

// The kinds of Step whose panel has rules of its own here.
export type CheckedKind = keyof typeof stepSchemas
