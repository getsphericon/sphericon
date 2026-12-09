import { HttpResponse } from 'msw'
import { expect, test } from 'vitest'
import { userEvent } from 'vitest/browser'

import { handleSiteSignupSurveySubmit } from '../../generated/site/msw.gen.ts'
import { Route as indexRoute } from '../../routes/index.tsx'
import { Route } from '../../routes/signup-survey.tsx'
import { expectAccessible } from '../../test/expectAccessible.ts'
import { problem } from '../../test/problem.ts'
import type { Screen } from '../../test/renderWithProviders.tsx'
import { renderWithRouter } from '../../test/renderWithRouter.tsx'
import { routeMount } from '../../test/routeMount.ts'
import { worker } from '../../test/worker.ts'
import { SignupSurveyPage } from './signup-survey.tsx'

function captureSubmissions() {
  const bodies: unknown[] = []
  worker.use(
    handleSiteSignupSurveySubmit(async ({ request }) => {
      bodies.push(await request.json())
      return new HttpResponse(null, { status: 204 })
    }),
  )
  return bodies
}

async function renderSurvey() {
  return await renderWithRouter(<SignupSurveyPage />, routeMount(Route))
}

// Answers the three required questions (Founder, Just me, Tracking visitors) and lands on the
// optional last screen.
async function answerRequired(screen: Screen) {
  await screen.getByLabelText('Founder').click()
  await screen.getByRole('button', { name: 'Next' }).click()
  await screen.getByLabelText('Just me').click()
  await screen.getByRole('button', { name: 'Next' }).click()
  await screen.getByLabelText('Tracking visitors').click()
  await screen.getByRole('button', { name: 'Next' }).click()
}

test('a required question does not let the User on without an answer', async () => {
  const { screen } = await renderSurvey()

  await screen.getByRole('button', { name: 'Next' }).click()
  await expect.element(screen.getByText('This field is required')).toBeInTheDocument()
  await expectAccessible()
  await expect.element(screen.getByText('What do you do?')).toBeVisible()

  await screen.getByLabelText('Founder').click()
  await userEvent.tab()
  await expect.element(screen.getByText('This field is required')).not.toBeInTheDocument()
  await screen.getByRole('button', { name: 'Next' }).click()
  await expect.element(screen.getByText('How many people work at your company?')).toBeVisible()
})

test('the Other choice needs its text before the User can go on', async () => {
  const { screen } = await renderSurvey()

  await screen.getByLabelText('Other').click()
  await screen.getByLabelText('Tell us more').fill('   ')
  await screen.getByRole('button', { name: 'Next' }).click()
  await expect
    .element(screen.getByLabelText('Tell us more'))
    .toHaveAccessibleDescription('This field is required')

  await screen.getByLabelText('Tell us more').fill('Designer')
  await screen.getByRole('button', { name: 'Next' }).click()
  await expect.element(screen.getByText('How many people work at your company?')).toBeVisible()
})

test('no screen has a Skip button', async () => {
  const { screen } = await renderSurvey()

  await expect.element(screen.getByText('What do you do?')).toBeInTheDocument()
  const skipButton = screen.getByRole('button', { name: /skip/i }).elements()
  expect(skipButton).toEqual([])
  await answerRequired(screen)
  await expect.element(screen.getByText('Where did you hear about us?')).toBeVisible()
  await expect.element(screen.getByRole('button', { name: /skip/i })).not.toBeInTheDocument()
})

test('the last question is optional and nothing is sent before it', async () => {
  const bodies = captureSubmissions()
  const { screen } = await renderSurvey()

  await answerRequired(screen)

  await expect.element(screen.getByRole('button', { name: 'Finish' })).toBeEnabled()
  expect(bodies).toEqual([])
})

// The form sends every answer it holds (ADR 0206): a skipped question as null, each text as typed,
// which the server keeps only with its `other` choice.
const UNANSWERED = {
  roleOther: '',
  companySizeOther: '',
  mainGoalOther: '',
  heardFrom: null,
  heardFromOther: '',
}

test('finishing without the optional answer sends the three required ones and leaves', async () => {
  const bodies = captureSubmissions()
  const { screen, router } = await renderSurvey()
  await answerRequired(screen)

  await screen.getByRole('button', { name: 'Finish' }).click()

  await expect
    .poll(() => bodies)
    .toEqual([{ ...UNANSWERED, role: 'founder', companySize: '1', mainGoal: 'tracking' }])
  await expect.poll(() => router.state.location.pathname).toBe(indexRoute.to)
})

test('sends the optional answer with its other text', async () => {
  const bodies = captureSubmissions()
  const { screen } = await renderSurvey()
  await answerRequired(screen)

  await screen.getByLabelText('Other').click()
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

test('a 409 means the survey is not due: the page is left without an error', async () => {
  worker.use(handleSiteSignupSurveySubmit(() => problem(409, 'the sign-up survey is not due')))
  const { screen, router } = await renderSurvey()
  await answerRequired(screen)

  await screen.getByRole('button', { name: 'Finish' }).click()

  await expect.poll(() => router.state.location.pathname).toBe(indexRoute.to)
  const theSignUpSurveyIsMessage = screen.getByText('the sign-up survey is not due').elements()
  expect(theSignUpSurveyIsMessage).toEqual([])
})
