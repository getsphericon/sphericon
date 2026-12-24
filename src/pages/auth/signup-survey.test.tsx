import { http } from 'msw'
import type { PathParams } from 'msw'
import { expect, test } from 'vitest'
import { page, userEvent } from 'vitest/browser'

import type { SiteSignupSurveyInput } from '../../generated/site-orval/models.ts'
import { getSiteSignUpSurveyAnswersCreateUrl } from '../../generated/site-orval/site-user/site-user.ts'
import { Route as indexRoute } from '../../routes/index.tsx'
import { Route } from '../../routes/sign-up_/survey.tsx'
import { expectAccessible } from '../../test/expectAccessible.ts'
import { recording } from '../../test/recording.ts'
import type { Screen } from '../../test/renderWithProviders.tsx'
import { renderWithRouter } from '../../test/renderWithRouter.tsx'
import { routeMount } from '../../test/routeMount.ts'
import { siteRefusal } from '../../test/siteRefusal.ts'
import { worker } from '../../test/worker.ts'
import { SignupSurveyPage } from './signup-survey.tsx'

function captureSubmissions() {
  const bodies: unknown[] = []
  worker.use(
    http.post<PathParams, SiteSignupSurveyInput>(
      getSiteSignUpSurveyAnswersCreateUrl(),
      recording(bodies),
    ),
  )
  return bodies
}

async function renderSurvey() {
  return await renderWithRouter(<SignupSurveyPage />, routeMount(Route))
}

// Answers the three required questions and lands on the optional last screen.
async function answerRequired(screen: Screen, goal = 'Track website activity') {
  await screen.getByRole('radio', { name: 'Founder or business owner' }).click()
  await screen.getByRole('button', { name: 'Next' }).click()
  await screen.getByRole('radio', { name: 'Just me' }).click()
  await screen.getByRole('button', { name: 'Next' }).click()
  await screen.getByRole('radio', { name: goal }).click()
  await screen.getByRole('button', { name: 'Next' }).click()
}

test('a required question does not let the User on without an answer', async () => {
  const { screen } = await renderSurvey()

  await screen.getByRole('button', { name: 'Next' }).click()
  await expect.element(screen.getByText('This field is required')).toBeInTheDocument()
  await expectAccessible()
  await expect
    .element(screen.getByRole('heading', { name: 'Which best describes your role?' }))
    .toBeVisible()

  await screen.getByRole('radio', { name: 'Founder or business owner' }).click()
  await userEvent.tab()
  await expect.element(screen.getByText('This field is required')).not.toBeInTheDocument()
  await screen.getByRole('button', { name: 'Next' }).click()
  await expect
    .element(screen.getByRole('heading', { name: 'How many people work at your organization?' }))
    .toBeVisible()
})

test('a question the User has just reached shows no error', async () => {
  const { screen } = await renderSurvey()

  await screen.getByRole('radio', { name: 'Founder or business owner' }).click()
  await screen.getByRole('button', { name: 'Next' }).click()
  await expect
    .element(screen.getByRole('heading', { name: 'How many people work at your organization?' }))
    .toBeVisible()
  await expect.element(screen.getByText('This field is required')).not.toBeInTheDocument()

  await screen.getByRole('radio', { name: 'Just me' }).click()
  await screen.getByRole('button', { name: 'Next' }).click()
  await expect
    .element(screen.getByRole('heading', { name: 'What would you like to do first in Sphericon?' }))
    .toBeVisible()
  await expect.element(screen.getByText('This field is required')).not.toBeInTheDocument()
})

test('radio cards work with the keyboard and Back restores the previous choice on a phone', async () => {
  await page.viewport(390, 844)
  const { screen } = await renderSurvey()

  await expect.element(screen.getByText('Question 1 of 4')).toBeVisible()
  await expect.element(screen.getByRole('button', { name: 'Back' })).not.toBeInTheDocument()
  const roles = screen.getByRole('radiogroup', { name: 'Which best describes your role?' })
  const founder = roles.getByRole('radio', { name: 'Founder or business owner' })
  const marketing = roles.getByRole('radio', { name: 'Marketing', exact: true })
  await userEvent.tab()
  await expect.element(founder).toHaveFocus()
  await userEvent.keyboard('{ArrowDown}')
  await expect.element(marketing).toBeChecked()

  await userEvent.tab()
  await userEvent.keyboard('{Enter}')
  await expect
    .element(screen.getByRole('heading', { name: 'How many people work at your organization?' }))
    .toHaveFocus()
  await screen.getByRole('button', { name: 'Back' }).click()
  await expect
    .element(screen.getByRole('heading', { name: 'Which best describes your role?' }))
    .toHaveFocus()
  await expect.element(marketing).toBeChecked()
})

test('the Other choice needs its text before the User can go on', async () => {
  const { screen } = await renderSurvey()

  await screen.getByRole('radio', { name: 'Other' }).click()
  await screen.getByLabelText('Tell us more').fill('   ')
  await screen.getByRole('button', { name: 'Next' }).click()
  await expect
    .element(screen.getByLabelText('Tell us more'))
    .toHaveAccessibleDescription('This field is required')

  await screen.getByLabelText('Tell us more').fill('Designer')
  await screen.getByRole('button', { name: 'Next' }).click()
  await expect
    .element(screen.getByRole('heading', { name: 'How many people work at your organization?' }))
    .toBeVisible()
})

test('the last question is optional and nothing is sent before it', async () => {
  const bodies = captureSubmissions()
  const { screen } = await renderSurvey()

  await answerRequired(screen)

  await expect.element(screen.getByText('Optional')).toBeVisible()
  await expect.element(screen.getByRole('button', { name: 'Finish' })).toBeEnabled()
  expect(bodies).toEqual([])
})

// The form sends every answer it holds (ADR 0206): a skipped question as null, each text as typed,
// which the server keeps only with its choice. Who recommended is blank with any other source.
const UNANSWERED = {
  roleOther: '',
  companySizeOther: '',
  mainGoalOther: '',
  heardFrom: null,
  heardFromOther: '',
  recommendedBy: '',
}

test.each([
  ['Manage contacts and segments', 'contacts'],
  ["I'm just exploring", 'exploring'],
])('sends %s without an optional answer and leaves', async (goal, mainGoal) => {
  const bodies = captureSubmissions()
  const { screen, router } = await renderSurvey()
  await answerRequired(screen, goal)

  await screen.getByRole('button', { name: 'Finish' }).click()

  await expect
    .poll(() => bodies)
    .toEqual([{ ...UNANSWERED, role: 'founder', companySize: '1', mainGoal }])
  await expect.poll(() => router.state.location.pathname).toBe(indexRoute.to)
})

test('sends the optional answer with its other text', async () => {
  const bodies = captureSubmissions()
  const { screen } = await renderSurvey()
  await answerRequired(screen)

  await screen.getByRole('radio', { name: 'Other' }).click()
  await screen.getByLabelText('Tell us more').fill('  A podcast ')
  await screen.getByRole('button', { name: 'Finish' }).click()

  await expect
    .poll(() => bodies)
    .toEqual([
      {
        ...UNANSWERED,
        role: 'founder',
        companySize: '1',
        mainGoal: 'tracking',
        heardFrom: 'other',
        heardFromOther: '  A podcast ',
      },
    ])
})

test('a recommendation asks who made it, and sends the answer', async () => {
  const bodies = captureSubmissions()
  const { screen } = await renderSurvey()
  await answerRequired(screen)

  await screen.getByRole('radio', { name: 'Word of mouth' }).click()
  await screen.getByLabelText('Recommended by').fill('Grace Hopper')
  await screen.getByRole('radio', { name: 'Word of mouth' }).click()
  await expectAccessible()
  await screen.getByRole('button', { name: 'Finish' }).click()

  await expect
    .poll(() => bodies)
    .toEqual([
      {
        ...UNANSWERED,
        role: 'founder',
        companySize: '1',
        mainGoal: 'tracking',
        heardFrom: 'recommendation',
        recommendedBy: 'Grace Hopper',
      },
    ])
})

test('who recommended is neither shown nor sent with another choice', async () => {
  const bodies = captureSubmissions()
  const { screen } = await renderSurvey()
  await answerRequired(screen)

  await screen.getByRole('radio', { name: 'Word of mouth' }).click()
  await screen.getByLabelText('Recommended by').fill('Grace Hopper')
  await screen.getByRole('radio', { name: 'Search engine' }).click()
  await expect.element(screen.getByLabelText('Recommended by')).not.toBeInTheDocument()
  await screen.getByRole('button', { name: 'Finish' }).click()

  await expect
    .poll(() => bodies)
    .toEqual([
      {
        ...UNANSWERED,
        role: 'founder',
        companySize: '1',
        mainGoal: 'tracking',
        heardFrom: 'search',
      },
    ])
})

test('a 409 means the survey is not due: the page is left without an error', async () => {
  worker.use(
    http.post<PathParams, SiteSignupSurveyInput>(getSiteSignUpSurveyAnswersCreateUrl(), () =>
      siteRefusal(409, { fields: {}, form: 'the sign-up survey is not due' }),
    ),
  )
  const { screen, router } = await renderSurvey()
  await answerRequired(screen)

  await screen.getByRole('button', { name: 'Finish' }).click()

  await expect.poll(() => router.state.location.pathname).toBe(indexRoute.to)
  const theSignUpSurveyIsMessage = screen.getByText('the sign-up survey is not due').elements()
  expect(theSignUpSurveyIsMessage).toEqual([])
})
