import { expect, test } from 'vitest'

import { SignupItemKind } from '../generated/site-orval/models.ts'
import type { SiteSignupItem } from '../generated/site-orval/models.ts'
import { blankAnswers } from './signupItems.ts'

const terms: SiteSignupItem = {
  key: 'terms',
  title: 'Terms of service',
  kind: SignupItemKind.required_acceptance,
  version: 'v2',
}
const news: SiteSignupItem = {
  key: 'news',
  title: 'News',
  kind: SignupItemKind.optional_consent,
  version: 'v1',
}
const notice: SiteSignupItem = {
  key: 'notice',
  title: 'Notice',
  kind: SignupItemKind.notice,
  version: 'v1',
}

test('answers every item shown at its version, each box unticked and each notice only named', () => {
  expect(blankAnswers([terms, news, notice])).toEqual([
    { key: 'terms', version: 'v2', accepted: false },
    { key: 'news', version: 'v1', accepted: false },
    { key: 'notice', version: 'v1' },
  ])
})
