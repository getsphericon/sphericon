import { SignupItemKind } from '../generated/site-orval/models.ts'
import type { SiteSignupItem } from '../generated/site-orval/models.ts'

// The required acceptance a form that sets up an account asks (ADR 0062), and the name its box has.
export const SIGNUP_TERMS: SiteSignupItem = {
  key: 'terms',
  line: 'I agree to the [Terms of service](https://example.com/terms/2026-02-01) and the [Rules](https://example.com/rules/2026-02-01)',
  kind: SignupItemKind.required_acceptance,
  version: 2,
}
export const SIGNUP_TERMS_NAME = 'I agree to the Terms of service and the Rules'

// The Sign-up items of an Instance that has them: one of each kind.
export const SIGNUP_ITEMS: SiteSignupItem[] = [
  SIGNUP_TERMS,
  {
    key: 'news',
    line: 'I want to read News from us',
    kind: SignupItemKind.optional_consent,
    version: 1,
  },
  {
    key: 'data-notice',
    line: '[How we use your data](https://example.com/privacy/2026-01-01)',
    kind: SignupItemKind.notice,
    version: 1,
  },
]
