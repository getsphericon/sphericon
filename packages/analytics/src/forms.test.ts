import { http, HttpResponse } from 'msw'
import { assert, expect, onTestFinished, test, vi } from 'vitest'
import { page, userEvent } from 'vitest/browser'

import { inTurn } from '../../../src/test/answers.ts'
import { testMount } from '../../../src/test/trackerForms.ts'
import { worker } from '../../../src/test/worker.ts'
import { formPhrases } from './formPhrases.ts'
import { renderForm } from './formPopup.ts'
import { formChallenge, formTestDocument, signupFields } from './formTestDocument.ts'
import type { FormSubmitInput } from './generated/forms/models.ts'
import { initTracking, track } from './index.ts'

test('loads the published popup with tracking denied and keeps its answers when a refresh replaces it', async () => {
  const key = 'ck_public_form'
  const requests: string[] = []
  const fillingIds: string[] = []
  const pageURL = new URL(window.location.href)
  const next = new URL('#next-offer', pageURL)
  onTestFinished(() => window.history.replaceState(null, '', pageURL))
  let publishedVersion = '82'
  const config = () =>
    HttpResponse.json(
      {
        requireTrackerConsent: true,
        sites: [],
        forms: [
          {
            id: '51',
            version: publishedVersion,
            audience: 'everyone',
            format: 'popup',
            rules: { visitor: 'returning', minPages: 3 },
          },
        ],
      },
      { headers: { Age: '59' } },
    )
  const submit = inTurn(
    () => HttpResponse.error(),
    () => HttpResponse.json({ outcome: 'accepted' }),
  )
  const runtime = new URL('./formDisplay.ts', import.meta.url)
  worker.use(
    http.get('/forms/config', ({ request }) => {
      requests.push(`config:${request.cache}:${new URL(request.url).searchParams.get('key')}`)
      return config()
    }),
    http.get('/forms/display.js', () => {
      requests.push('display')
      return new HttpResponse(`export { createFormDisplay } from ${JSON.stringify(runtime.href)}`, {
        headers: { 'Content-Type': 'text/javascript' },
      })
    }),
    http.get('/forms/content', ({ request }) => {
      const query = new URL(request.url).searchParams
      requests.push(`content:${query.get('key')}:${query.get('id')}:${query.get('version')}`)
      return HttpResponse.json({
        id: '51',
        version: '82',
        content: {
          root: {
            props: {
              theme: {
                background: '#ffffff',
                text: '#172b4d',
                accent: '#1459c7',
                accentText: '#ffffff',
              },
              capture: [
                { type: 'Heading', props: { id: 'heading', text: 'Join the newsletter' } },
                {
                  type: 'Image',
                  props: {
                    id: 'offer',
                    url: 'https://media.example/offer.png',
                    alt: 'Monthly offer',
                  },
                },
                {
                  type: 'UrlButton',
                  props: {
                    id: 'details',
                    url: 'https://shop.example/details',
                    label: 'Offer details',
                  },
                },
                { type: 'Email', props: { id: 'email', label: 'Your address' } },
                {
                  type: 'FirstName',
                  props: { id: 'first-name', label: 'What should we call you?' },
                },
                {
                  type: 'Permission',
                  props: { id: 'permission', label: 'Allow tracking of opens and clicks' },
                },
                { type: 'Button', props: { id: 'submit', label: 'Join', action: 'submit' } },
              ],
              success: [
                { type: 'Text', props: { id: 'done', text: 'Look for news in your inbox.' } },
                {
                  type: 'UrlButton',
                  props: { id: 'next', url: next.href, label: 'See what’s next' },
                },
                {
                  type: 'Image',
                  props: {
                    id: 'bonus',
                    url: 'https://media.example/bonus.png',
                    alt: 'Your bonus',
                  },
                },
                { type: 'CloseButton', props: { id: 'dismiss', label: 'Back to shopping' } },
              ],
            },
          },
          content: [],
        },
      })
    }),
    http.get('https://media.example/:image', () => HttpResponse.error()),
    http.get('/forms/challenge', formChallenge),
    http.post<never, FormSubmitInput>('/forms/submissions', async ({ request }) => {
      const payload = await request.json()
      fillingIds.push(payload.submissionId)
      expect(payload).not.toHaveProperty('visitorId')
      expect(payload).not.toHaveProperty('context')
      expect(payload).toHaveProperty('device', expect.stringMatching(/^(desktop|mobile)$/))
      expect(payload).toMatchObject({
        key,
        id: '51',
        version: '82',
        email: 'visitor@example.com',
        firstName: 'Alex',
        permission: true,
      })
      return submit()
    }),
    http.post('https://track.example/collect/*', () => HttpResponse.error()),
  )
  window._spq = [['setTrackerConsent', 'denied']]
  initTracking({
    collectKey: key,
    baseUrl: 'https://track.example',
    formUrl: window.location.origin,
  })
  track('page_view')

  const dialog = page.getByRole('dialog', { name: 'Join the newsletter' })
  await expect.element(dialog).toBeVisible()
  await expect.element(dialog.getByRole('img', { name: 'Monthly offer' })).toBeVisible()
  await expect
    .element(dialog.getByRole('link', { name: 'Offer details' }))
    .toHaveAttribute('href', 'https://shop.example/details')
  await expect
    .element(dialog.getByRole('checkbox', { name: 'Allow tracking of opens and clicks' }))
    .not.toBeChecked()
  await dialog.getByRole('textbox', { name: 'What should we call you?' }).fill('Alex')
  const popupRequests = [`config:default:${key}`, 'display', `content:${key}:51:82`]
  // The configuration is a second from its refresh, so on a slow machine refreshes may follow already.
  expect(requests.slice(0, popupRequests.length)).toEqual(popupRequests)
  expect(document.cookie).not.toContain('sph_vid_ck_public_form=')
  await dialog.getByLabelText('Your address').fill('visitor@example.com')
  publishedVersion = '83'
  const beforeRefresh = requests.length
  await vi.waitFor(
    () => expect(requests.slice(beforeRefresh)).toContain(`config:no-cache:${key}`),
    { timeout: 3000 },
  )
  // The new version is read from the configuration alone: the open popup's content is not asked again.
  expect(new Set(requests.slice(popupRequests.length))).toEqual(new Set([`config:no-cache:${key}`]))
  await expect.element(dialog).toBeVisible()
  await expect.element(dialog.getByLabelText('Your address')).toHaveValue('visitor@example.com')
  await dialog.getByLabelText('Allow tracking of opens and clicks').click()
  await dialog.getByRole('button', { name: 'Join' }).click()
  await expect.element(dialog.getByRole('alert')).toBeVisible()
  await dialog.getByRole('button', { name: 'Join' }).click()
  await expect.element(dialog.getByText('Look for news in your inbox.')).toBeVisible()
  const [submissionId] = fillingIds
  expect(submissionId).toEqual(expect.any(String))
  expect(fillingIds).toEqual([submissionId, submissionId])
  await expect.element(dialog.getByRole('img', { name: 'Your bonus' })).toBeVisible()
  const nextLink = dialog.getByRole('link', { name: 'See what’s next' })
  await expect.element(nextLink).toHaveAttribute('href', next.href)
  await nextLink.click()
  await expect.poll(() => window.location.hash).toBe('#next-offer')
  expect(fillingIds).toEqual([submissionId, submissionId])
  const dismiss = dialog.getByRole('button', { name: 'Back to shopping' }).element()
  assert(dismiss instanceof HTMLButtonElement)
  dismiss.focus()
  await userEvent.keyboard('{Enter}')
  await expect.element(dialog).not.toBeInTheDocument()
})

test('keeps invalid draft targets out of the DOM and restores focus after a close action', async () => {
  const opener = document.createElement('button')
  opener.textContent = 'Open the signup'
  document.body.append(opener)
  onTestFinished(() => opener.remove())
  opener.focus()

  renderForm(
    formTestDocument('Draft signup', [
      {
        type: 'Image',
        props: { id: 'image', url: 'data:image/svg+xml,invalid', alt: 'Draft image' },
      },
      { type: 'UrlButton', props: { id: 'link', url: 'javascript:void(0)', label: 'Draft link' } },
      { type: 'CloseButton', props: { id: 'dismiss', label: 'No thanks' } },
    ]),
    { format: 'popup', mount: document.body },
    { preview: true, requireVerifiedAddress: () => false },
  )
  const dialog = page.getByRole('dialog', { name: 'Draft signup' })
  await expect.element(dialog.getByText('Draft image')).toBeVisible()
  await expect.element(dialog.getByText('Draft link')).toBeVisible()
  await expect.element(dialog.getByRole('img')).not.toBeInTheDocument()
  await expect.element(dialog.getByRole('link')).not.toBeInTheDocument()
  await expect.element(dialog.getByRole('button', { name: 'Close', exact: true })).toBeVisible()
  await dialog.getByRole('button', { name: 'No thanks' }).click()
  await expect.element(dialog).not.toBeInTheDocument()
  await expect.element(page.getByRole('button', { name: 'Open the signup' })).toHaveFocus()
})

test('carries a hidden field a person never meets and sends what a bot writes into it', async () => {
  const sent: FormSubmitInput[] = []
  worker.use(
    http.get('/forms/challenge', formChallenge),
    http.post<never, FormSubmitInput>('/forms/submissions', async ({ request }) => {
      sent.push(await request.json())
      return HttpResponse.json({ outcome: 'accepted' })
    }),
  )
  const mount = testMount()
  const element = renderForm(
    formTestDocument('Sign up', signupFields),
    { format: 'popup', mount },
    {
      origin: window.location.origin,
      key: 'ck_public_form',
      id: '51',
      version: '82',
      requireVerifiedAddress: () => false,
    },
  )
  const dialog = page.getByRole('dialog', { name: 'Sign up' })
  const trap = element.querySelector<HTMLInputElement>('input[name="sph-extra"]')
  assert(trap)
  expect(trap.getBoundingClientRect().right).toBeLessThan(0)
  expect(trap.autocomplete).toBe('off')
  // Screen readers are offered the email alone, and the keyboard goes from it to the buttons.
  expect(dialog.getByRole('textbox').elements()).toEqual([dialog.getByLabelText('Email').element()])
  await dialog.getByLabelText('Email').fill('visitor@example.com')
  const shadow = element.getRootNode()
  assert(shadow instanceof ShadowRoot)
  await userEvent.tab()
  expect(shadow.activeElement).toBe(dialog.getByRole('button', { name: 'Submit' }).element())
  await userEvent.tab()
  expect(shadow.activeElement).toBe(dialog.getByRole('button', { name: 'Close' }).element())

  trap.value = 'https://example.com'
  await dialog.getByRole('button', { name: 'Submit' }).click()
  await expect.element(dialog.getByText('Thank you.')).toBeVisible()
  expect(sent).toEqual([expect.objectContaining({ honeypot: 'https://example.com' })])
})

test('shows a final message when the displayed version is closed', async () => {
  worker.use(
    http.get('/forms/challenge', formChallenge),
    http.post<never, FormSubmitInput>('/forms/submissions', async ({ request }) => {
      const answers = await request.json()
      expect(answers).not.toHaveProperty('firstName')
      expect(answers).not.toHaveProperty('permission')
      return new HttpResponse(null, { status: 410 })
    }),
  )
  const onComplete = vi.fn<() => void>()
  renderForm(
    formTestDocument('Sign up', signupFields),
    { format: 'popup', mount: document.body },
    {
      origin: window.location.origin,
      key: 'ck_public_form',
      id: '51',
      version: '82',
      requireVerifiedAddress: () => false,
      onComplete,
    },
  )
  const dialog = page.getByRole('dialog', { name: 'Sign up' })
  await dialog.getByLabelText('Email').fill('visitor@example.com')
  await dialog.getByRole('button', { name: 'Submit' }).click()
  await expect
    .element(dialog.getByRole('alert'))
    .toHaveTextContent('This form is no longer accepting submissions.')
  await expect.element(dialog.getByLabelText('Email')).toHaveValue('visitor@example.com')
  await expect.element(dialog.getByRole('button', { name: 'Submit' })).toBeDisabled()
  expect(onComplete).not.toHaveBeenCalled()
  await dialog.getByRole('button', { name: 'Close' }).click()
})

test.each([
  ['es-MX', formPhrases.es.failed, formPhrases.es.close],
  // No valid language tag, yet a browser may send it.
  ['en-US@posix', 'The form could not be submitted. Try again.', 'Close'],
])(
  'a form says its own phrases in the language of a browser that prefers %s',
  async (preferred, failed, close) => {
    const languages = vi.spyOn(navigator, 'languages', 'get').mockReturnValue([preferred])
    onTestFinished(() => languages.mockRestore())
    worker.use(
      http.get('/forms/challenge', formChallenge),
      http.post('/forms/submissions', () => new HttpResponse(null, { status: 500 })),
    )
    renderForm(
      formTestDocument('Sign up', signupFields),
      { format: 'popup', mount: document.body },
      {
        origin: window.location.origin,
        key: 'ck_public_form',
        id: '51',
        version: '82',
        requireVerifiedAddress: () => false,
      },
    )
    const dialog = page.getByRole('dialog', { name: 'Sign up' })
    await dialog.getByLabelText('Email').fill('visitor@example.com')
    await dialog.getByRole('button', { name: 'Submit' }).click()

    await expect.element(dialog.getByRole('alert')).toHaveTextContent(failed)
    await dialog.getByRole('button', { name: close }).click()
  },
)

test('shows a refused email inline and submits the same filling once the address is fixed', async () => {
  const sent: FormSubmitInput[] = []
  const detail =
    'the domain of this email address does not accept mail; check the address for a typo or use another one'
  const replies = inTurn(
    () =>
      HttpResponse.json(
        {
          code: 'invalid_request',
          status: 400,
          errors: [{ pointer: '/email', code: 'invalid_value', detail }],
        },
        { status: 400, headers: { 'Content-Type': 'application/problem+json' } },
      ),
    () => HttpResponse.json({ outcome: 'accepted' }),
  )
  worker.use(
    http.get('/forms/challenge', formChallenge),
    http.post<never, FormSubmitInput>('/forms/submissions', async ({ request }) => {
      sent.push(await request.json())
      return replies()
    }),
  )
  const onComplete = vi.fn<() => void>()
  const mount = testMount()
  renderForm(
    formTestDocument('Sign up', signupFields),
    { format: 'popup', mount },
    {
      origin: window.location.origin,
      key: 'ck_public_form',
      id: '51',
      version: '82',
      requireVerifiedAddress: () => false,
      onComplete,
    },
  )
  const dialog = page.getByRole('dialog', { name: 'Sign up' })
  const email = dialog.getByLabelText('Email')
  await email.fill('visitor@nowhere.example')
  await dialog.getByRole('button', { name: 'Submit' }).click()
  await expect.element(email).toHaveAccessibleDescription(detail)
  await expect.element(email).toHaveValue('visitor@nowhere.example')
  expect(onComplete).not.toHaveBeenCalled()

  await email.fill('visitor@example.org')
  await expect.element(dialog.getByText(detail)).not.toBeInTheDocument()
  await dialog.getByRole('button', { name: 'Submit' }).click()
  await expect.element(dialog.getByText('Thank you.')).toBeVisible()
  expect(onComplete.mock.calls).toEqual([[]])
  const submissionId = sent[0]?.submissionId
  expect(submissionId).toEqual(expect.any(String))
  expect(sent).toEqual([
    expect.objectContaining({ email: 'visitor@nowhere.example', submissionId }),
    expect.objectContaining({ email: 'visitor@example.org', submissionId }),
  ])
})

test('styles the form in the customer document under a restrictive style policy', async () => {
  const frame = document.createElement('iframe')
  frame.srcdoc = `
    <meta http-equiv="Content-Security-Policy" content="style-src 'self'">
    <button type="button">Back to the page</button>
  `
  const loaded = new Promise<void>((resolve) => {
    frame.addEventListener('load', () => resolve(), { once: true })
  })
  document.body.append(frame)
  try {
    await loaded
    const customer = frame.contentDocument
    assert(customer)
    const view = customer.defaultView
    assert(view)
    const hostile = new view.CSSStyleSheet()
    hostile.replaceSync(`
      html { font-size: 62.5%; }
      button, input { display: none !important; }
    `)
    customer.adoptedStyleSheets = [hostile]
    const returnFocus = customer.querySelector('button')
    assert(returnFocus)
    // Hide inputs and buttons outside the isolated form, except for the page's focus target.
    hostile.insertRule('body > button { display: inline !important; }')
    returnFocus.focus()

    const dialog = renderForm(
      formTestDocument('A themed signup', [
        { type: 'Email', props: { id: 'email', label: 'Your email address' } },
        { type: 'Button', props: { id: 'submit', label: 'Subscribe', action: 'submit' } },
      ]),
      { format: 'popup', mount: customer.body },
      {
        origin: window.location.origin,
        key: 'ck_public_form',
        id: '51',
        version: '82',
        requireVerifiedAddress: () => false,
      },
    )
    expect(dialog.matches(':modal')).toBe(true)
    expect(view.getComputedStyle(dialog).fontSize).toBe('16px')
    expect(view.getComputedStyle(dialog).backgroundColor).toBe('rgb(255, 255, 255)')
    const subscribe = dialog.querySelector('button[type="submit"]')
    assert(subscribe)
    expect(view.getComputedStyle(subscribe).display).not.toBe('none')
    expect(view.getComputedStyle(subscribe).backgroundColor).toBe('rgb(20, 89, 199)')
    returnFocus.focus()
    expect(customer.activeElement).not.toBe(returnFocus)

    const close = dialog.querySelector<HTMLButtonElement>('button[type="button"]')
    assert(close)
    close.click()
    await expect.poll(() => customer.activeElement).toBe(returnFocus)
  } finally {
    frame.remove()
  }
})

test.each([
  { choice: 'Use suggested email', acceptedEmail: 'edited@gmail.com' },
  { choice: 'Keep email as typed', acceptedEmail: 'edited@gmai.com' },
])(
  'reviews the edited email and preserves the filling on retry with $choice',
  async ({ choice, acceptedEmail }) => {
    const sent: FormSubmitInput[] = []
    const replies = inTurn(
      () => HttpResponse.json({ outcome: 'emailSuggestion', suggestedEmail: 'first@gmail.com' }),
      () => HttpResponse.json({ outcome: 'emailSuggestion', suggestedEmail: 'edited@gmail.com' }),
      () => new HttpResponse(null, { status: 500 }),
      () => HttpResponse.json({ outcome: 'accepted' }),
    )
    worker.use(
      http.get('/forms/challenge', formChallenge),
      http.post<never, FormSubmitInput>('/forms/submissions', async ({ request }) => {
        sent.push(await request.json())
        return replies()
      }),
    )

    const complete = vi.fn<() => void>()
    const mount = testMount()
    renderForm(
      formTestDocument('Review the email', [
        { type: 'FirstName', props: { id: 'first-name', label: 'First name' } },
        { type: 'Email', props: { id: 'email', label: 'Email' } },
        { type: 'Permission', props: { id: 'permission', label: 'Allow tracking' } },
        { type: 'Button', props: { id: 'submit', label: 'Submit', action: 'submit' } },
      ]),
      { format: 'popup', mount },
      {
        origin: window.location.origin,
        key: 'ck_public_form',
        id: '51',
        version: '82',
        requireVerifiedAddress: () => false,
        onComplete: complete,
      },
    )
    const dialog = page.getByRole('dialog', { name: 'Review the email' })
    await dialog.getByLabelText('First name').fill('Alex')
    await dialog.getByLabelText('Allow tracking').click()
    await dialog.getByLabelText('Email').fill('first@gmaii.com')
    await dialog.getByRole('button', { name: 'Submit' }).click()
    await expect.element(dialog.getByText('Did you mean first@gmail.com?')).toBeVisible()
    await expect.element(dialog.getByRole('button', { name: 'Submit' })).toBeDisabled()
    expect(complete).not.toHaveBeenCalled()
    await expect.element(dialog.getByLabelText('Email')).toHaveValue('first@gmaii.com')

    await dialog.getByLabelText('Email').fill('edited@gmai.com')
    await expect.element(dialog.getByText('Did you mean first@gmail.com?')).not.toBeInTheDocument()
    await dialog.getByRole('button', { name: 'Submit' }).click()
    await expect.element(dialog.getByText('Did you mean edited@gmail.com?')).toBeVisible()
    await dialog.getByRole('button', { name: choice }).click()
    await expect
      .element(dialog.getByText('The form could not be submitted. Try again.'))
      .toBeVisible()

    await expect.element(dialog.getByLabelText('Email')).toHaveValue(acceptedEmail)
    await expect.element(dialog.getByLabelText('First name')).toHaveValue('Alex')
    await expect.element(dialog.getByLabelText('Allow tracking')).toBeChecked()
    await dialog.getByRole('button', { name: 'Submit' }).click()
    await expect.element(dialog.getByText('Thank you.')).toBeVisible()
    expect(complete.mock.calls).toEqual([[]])
    const submissionId = sent[0]?.submissionId
    expect(submissionId).toEqual(expect.any(String))
    const reviewed = expect.objectContaining({
      email: acceptedEmail,
      reviewedEmail: acceptedEmail,
      firstName: 'Alex',
      permission: true,
      submissionId,
    })
    expect(sent).toEqual([
      expect.objectContaining({ email: 'first@gmaii.com', submissionId }),
      expect.objectContaining({ email: 'edited@gmai.com', submissionId }),
      reviewed,
      reviewed,
    ])
    expect(sent[1]).not.toHaveProperty('reviewedEmail')
    await dialog.getByRole('button', { name: 'Close' }).click()
  },
)
