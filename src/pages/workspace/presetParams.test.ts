import { expect, test } from 'vitest'

import type { PresetResource } from '../../generated/site/types.gen.ts'
import { formSchema, formUi } from './presetParams.ts'

const TEXTS = { keep: 'keep', rotates: 'rotates' }

const signed: PresetResource = {
  name: 'signed',
  description: 'A signed hook',
  paramsSchema: {
    type: 'object',
    required: ['secret', 'topic'],
    properties: {
      secret: { type: 'string', writeOnly: true },
      topic: { type: 'string' },
    },
  },
}

test('a Preset without properties has no params, so nothing is a secret', () => {
  const bare: PresetResource = {
    name: 'bare',
    description: '',
    paramsSchema: { type: 'object' },
  }

  expect(formSchema(bare, new Set())).toEqual({ type: 'object' })
  expect(formUi(bare, new Set(), TEXTS)).toEqual({ 'ui:submitButtonOptions': { norender: true } })
})

test('a stored secret is not required, and says a blank one keeps it', () => {
  const saved = new Set(['secret'])

  expect(formSchema(signed, saved).required).toEqual(['topic'])
  expect(formUi(signed, saved, TEXTS).secret).toEqual({
    'ui:widget': 'password',
    'ui:placeholder': 'keep',
    'ui:help': 'rotates',
  })
})

test('a secret with no stored value stays required', () => {
  const saved = new Set<string>()

  expect(formSchema(signed, saved).required).toEqual(['secret', 'topic'])
  expect(formUi(signed, saved, TEXTS).secret).toEqual({ 'ui:widget': 'password' })
})
