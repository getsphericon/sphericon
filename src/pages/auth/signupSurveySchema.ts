import type * as z from 'zod'

import { SiteSignupSurveyInput as zSiteSignupSurveyInput } from '../../generated/site-orval/forms.ts'
import type {
  SignupCompanySize,
  SignupGoal,
  SignupRole,
  SignupSource,
  SiteSignupSurveyInput,
} from '../../generated/site-orval/models.ts'

// A question is a field of the input that is not an `…Other` text.
export type Question = Exclude<keyof SiteSignupSurveyInput, `${string}Other`>

const QUESTIONS = ['role', 'companySize', 'mainGoal', 'heardFrom'] as const satisfies Question[]

// The `other` choice every question offers, which asks for a text of its own.
export const OTHER: SignupRole & SignupCompanySize & SignupGoal & SignupSource = 'other'

// The survey's schema: the contract's input, and an `other` choice needs its text. The text is
// sent as typed and the server trims it, so one of spaces only is no text here either. Every
// `…Other` text is sent whatever its question's choice: the server keeps it only with `other`
// (ADR 0206).
export const signupSurveySchema = zSiteSignupSurveyInput.superRefine(
  (values, ctx) => {
    for (const question of QUESTIONS) {
      const text = values[`${question}Other`] ?? ''
      if (values[question] === OTHER && text.trim() === '') {
        // The blank text is the issue's input, so it is worded as any missing value is.
        ctx.addIssue({ code: 'custom', path: [`${question}Other`], input: '' })
      }
    }
  },
  // A screen is checked while the later ones are still unanswered.
  { when: () => true },
)

// The survey as the form holds it: the contract's input, each required question null until one of
// its choices is picked (the schema refuses it then).
type SurveyInput = z.input<typeof signupSurveySchema>
type Required = 'role' | 'companySize' | 'mainGoal'
export type SurveyValues = Omit<SurveyInput, Required> & {
  [Q in Required]: SurveyInput[Q] | null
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
}
