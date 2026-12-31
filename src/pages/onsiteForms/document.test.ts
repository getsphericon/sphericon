import type { FormBlock, FormDocument } from '@sphericon/analytics/form-blocks'
import { expect, test } from 'vitest'

import type { SiteOnsiteFormPurpose } from '../../generated/site-orval/models.ts'
import { i18n } from '../../i18n.ts'
import { UNSAVED_BRAND_KIT } from '../../test/payloads.ts'
import { afterSubmitOf, documentErrors, starterDocument } from './document.ts'

const theme = {
  background: UNSAVED_BRAND_KIT.backgroundColor,
  text: UNSAVED_BRAND_KIT.textColor,
  accent: UNSAVED_BRAND_KIT.accentColor,
  accentText: UNSAVED_BRAND_KIT.buttonTextColor,
}
const started = (purpose: SiteOnsiteFormPurpose) => starterDocument(i18n.t, theme, purpose)

function thanking(...success: FormBlock[]): FormDocument {
  const { root } = started('capture')
  return { root: { props: { ...root.props, success } }, content: [] }
}

const checkInbox: FormBlock = { type: 'CheckInbox', props: { id: 'inbox', text: 'Check it' } }
const thanks: FormBlock = { type: 'Text', props: { id: 'thanks', text: 'Thank you' } }

test('a new form tells the visitor to check the inbox, and a new banner has no submit to follow', () => {
  expect(afterSubmitOf(started('capture'), true)).toEqual({
    confirmationEmail: true,
    checkInbox: true,
  })
  expect(afterSubmitOf(started('notice'), true)).toBeNull()
})

test('what follows a submit is read from the setting and the thank-you step', () => {
  expect(afterSubmitOf(thanking(thanks), false)).toEqual({
    confirmationEmail: false,
    checkInbox: false,
  })
})

test('a thank-you step needs a block that shows whatever the setting is', () => {
  const missing = { path: 'content.root.props.success', message: expect.any(String) }
  expect(documentErrors(i18n.t, 'popup', thanking(checkInbox))).toEqual([missing])
  expect(documentErrors(i18n.t, 'popup', thanking(thanks, checkInbox))).toEqual([])
})
