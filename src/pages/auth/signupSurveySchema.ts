import type * as z from 'zod'

import { SiteSignupSurveyInput as zSiteSignupSurveyInput } from '../../generated/site-orval/forms.ts'
import type {
  SignupCompanySize,
  SignupGoal,
  SignupRole,
  SignupSource,
  SiteSignupSurveyInput,
} from '../../generated/site-orval/models.ts'

// A question is a field of the input that is not the text of one of its choices.
export type Question = Exclude<keyof SiteSignupSurveyInput, `${string}Other` | 'recommendedBy'>

// The `other` choice every question offers, which asks for a text of its own.
export const OTHER: SignupRole & SignupCompanySize & SignupGoal & SignupSource = 'other'

// The survey as the form holds it: the contract's input, each required question null until one of
// its choices is picked.
const surveyValues = zSiteSignupSurveyInput.extend({
  role: zSiteSignupSurveyInput.shape.role.nullable(),
  companySize: zSiteSignupSurveyInput.shape.companySize.nullable(),
  mainGoal: zSiteSignupSurveyInput.shape.mainGoal.nullable(),
})
export type SurveyValues = z.input<typeof surveyValues>

// The schema of one screen: a required question needs its answer, and an `other` choice its text.
// It says nothing of the other questions, since the form keeps an error of a field that is not
// rendered and shows it as soon as its screen opens. The text is sent as typed and the server trims
// it, so one of spaces only is no text here either. Every `…Other` text is sent whatever its
// question's choice: the server keeps it only with `other` (ADR 0206).
export function screenSchema({ question, required }: { question: Question; required: boolean }) {
  return surveyValues.superRefine((values, ctx) => {
    // A blank value is the issue's input, so it is worded as any missing value is.
    if (required && values[question] === null) {
      ctx.addIssue({ code: 'custom', path: [question], input: null })
    }
    const text = values[`${question}Other`] ?? ''
    if (values[question] === OTHER && text.trim() === '') {
      ctx.addIssue({ code: 'custom', path: [`${question}Other`], input: '' })
    }
  })
}

export const blankSurvey: SurveyValues = {
  role: null,
  roleOther: '',
  companySize: null,
  companySizeOther: '',
  mainGoal: null,
  mainGoalOther: '',
  heardFrom: null,
  heardFromOther: '',
  recommendedBy: '',
}
