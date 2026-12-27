import { expect, test } from 'vitest'

import { SignupItemKind } from '../generated/site-orval/models.ts'
import type { SiteSignupItem } from '../generated/site-orval/models.ts'
import { blankAnswers } from './signupItems.ts'

const terms: SiteSignupItem = {
  key: 'terms',
  line: 'Terms of service',
  kind: SignupItemKind.required_acceptance,
  version: 2,
}
const news: SiteSignupItem = {
  key: 'news',
  line: 'News',
  kind: SignupItemKind.optional_consent,
  version: 1,
}
const notice: SiteSignupItem = {
  key: 'notice',
  line: 'Notice',
  kind: SignupItemKind.notice,
  version: 1,
}

test('answers every item shown at its version, each box unticked and each notice only named', () => {
  expect(blankAnswers([terms, news, notice])).toEqual([
    { key: 'terms', version: 2, accepted: false },
    { key: 'news', version: 1, accepted: false },
    { key: 'notice', version: 1 },
  ])
})
