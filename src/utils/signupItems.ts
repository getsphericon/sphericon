import { SignupItemKind } from '../generated/site-orval/models.ts'
import type { SiteSignupItem, SiteSignupItemAnswer } from '../generated/site-orval/models.ts'

// The answers a form that sets up an account starts from (ADR 0062): one per Sign-up item in
// effect, in their order, at the version shown, a box unticked and a notice only named. They are
// the form's `signupItems` as the request takes them, so a refused box is the field
// `signupItems[0].accepted` the form renders; with no items the form sends none.
export function blankAnswers(items: readonly SiteSignupItem[]): SiteSignupItemAnswer[] {
  return items.map((item) =>
    item.kind === SignupItemKind.notice
      ? { key: item.key, version: item.version }
      : { key: item.key, version: item.version, accepted: false },
  )
}
