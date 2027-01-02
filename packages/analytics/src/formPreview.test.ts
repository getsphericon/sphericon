import { http, HttpResponse } from 'msw'
import { expect, test, vi } from 'vitest'
import { page } from 'vitest/browser'

// oxlint-disable-next-line import/default -- Vite's raw import provides the script as a string.
import display from '../../../internal/server/assets/display.js?raw'
import tracker from '../../../internal/server/assets/t.js?raw'
import { worker } from '../../../src/test/worker.ts'
import type { PublicForm } from './formDisplay.ts'
import { formTestDocument, signupFields } from './formTestDocument.ts'

async function installTracker() {
  const script = document.createElement('script')
  script.dataset.collectKey = 'ck_preview'
  script.src = '/t.js'
  document.head.append(script)
  return new Promise<void>((resolve, reject) => {
    script.addEventListener(
      'load',
      () => {
        script.remove()
        resolve()
      },
      { once: true },
    )
    script.addEventListener('error', () => reject(new Error('The tracker did not load.')), {
      once: true,
    })
  })
}

function scriptResponse(source: string): Response {
  return new HttpResponse(source, { headers: { 'Content-Type': 'text/javascript' } })
}

function previewDocument(title: string) {
  const link = { id: 'preview-link', url: new URL('#preview-destination', location.href).href }
  const content = formTestDocument(title, [
    ...signupFields,
    { type: 'UrlButton', props: { ...link, label: 'Capture link' } },
  ])
  content.root.props.success.push({ type: 'UrlButton', props: { ...link, label: 'Success link' } })
  content.root.props.success.push({
    type: 'CheckInbox',
    props: { id: 'check-inbox', text: 'Check your inbox' },
  })
  return content
}

test('the installed tracker previews drafts and live forms without affecting the next visit', async () => {
  const tracked = vi.fn<() => Response>(() => HttpResponse.error())
  const submit = vi.fn<() => Response>(() => HttpResponse.error())
  const reads: string[] = []
  let displayRule: Pick<PublicForm, 'audience' | 'rules'> = {
    audience: 'personalized',
    rules: { manual: true },
  }
  const configuration = () =>
    HttpResponse.json({
      requireTrackerConsent: true,
      sites: [],
      forms: [
        {
          id: '91',
          version: '100',
          format: 'popup',
          requireVerifiedAddress: false,
          ...displayRule,
        },
      ],
    })
  worker.use(
    http.get('/t.js', () => scriptResponse(tracker)),
    http.get('/forms/display.js', () => scriptResponse(display)),
    http.post('/forms/preview', async ({ request }) => {
      expect(request.url).not.toContain('private-token')
      expect(request.referrer).not.toContain('private-token')
      expect(await request.json()).toEqual({ key: 'ck_preview', token: 'private-token' })
      expect(request.cache).toBe('no-store')
      reads.push(new URL(request.url).pathname)
      return HttpResponse.json({
        format: 'popup',
        content: previewDocument('Saved draft'),
        requireVerifiedAddress: true,
      })
    }),
    http.get('/forms/config', ({ request }) => {
      reads.push(new URL(request.url).pathname)
      return configuration()
    }),
    http.get('/forms/content', ({ request }) => {
      reads.push(new URL(request.url).pathname)
      return HttpResponse.json({
        id: '91',
        version: '100',
        content: previewDocument('Live version'),
      })
    }),
    http.get('/forms/challenge', submit),
    http.post('/forms/submissions', submit),
    http.post('/forms/audience-grants', tracked),
    http.post('/collect/*', tracked),
  )

  const previousURL = location.href
  const previousStorage = JSON.stringify(localStorage)
  const previousSession = JSON.stringify(sessionStorage)
  const previousCookies = document.cookie
  async function tryPreview({
    link,
    heading,
    remaining,
    success,
  }: Record<'link' | 'heading' | 'remaining', string> & { success: string[] }) {
    history.replaceState(history.state, '', link)
    window._spq = [
      ['setTrackerConsent', 'granted'],
      ['track', 'previewed', undefined],
    ]
    await installTracker()
    window._spq.push(['identify', { email: 'reviewer@example.com' }])
    const dialog = page.getByRole('dialog', { name: heading })
    await expect.element(dialog).toBeVisible()
    expect(location.search + location.hash).toBe(remaining)
    await dialog.getByRole('link', { name: 'Capture link' }).click()
    await expect.poll(() => location.hash).toBe('#preview-destination')
    history.replaceState(history.state, '', remaining)
    await dialog.getByLabelText('Email').fill('preview@example.com')
    await dialog.getByRole('button', { name: 'Submit' }).click()
    await expect.element(dialog.getByText('Thank you.')).toBeVisible()
    // The "check your inbox" block follows the Workspace's switch, as it does for a visitor.
    expect(
      dialog
        .getByRole('paragraph')
        .elements()
        .map((block) => block.textContent),
    ).toEqual(success)
    await dialog.getByRole('link', { name: 'Success link' }).click()
    await expect.poll(() => location.hash).toBe('#preview-destination')
    await dialog.getByRole('button', { name: 'Close' }).click()
    await expect.element(dialog).not.toBeInTheDocument()
    expect(submit).not.toHaveBeenCalled()
    expect(tracked).not.toHaveBeenCalled()
    expect(JSON.stringify(localStorage)).toEqual(previousStorage)
    expect(JSON.stringify(sessionStorage)).toEqual(previousSession)
    expect(document.cookie).toEqual(previousCookies)
  }

  try {
    await tryPreview({
      link: '?campaign=summer#section&sph_form_preview=private-token',
      heading: 'Saved draft',
      remaining: '?campaign=summer#section',
      success: ['Thank you.', 'Check your inbox'],
    })
    await tryPreview({
      link: '?sph_form=91',
      heading: 'Live version',
      remaining: '?sph_form=91',
      success: ['Thank you.'],
    })
    expect(reads).toEqual(['/forms/preview', '/forms/config', '/forms/content'])
    displayRule = {
      audience: 'everyone',
      rules: { showPopupDirectly: true, closeFrequency: 'never' },
    }
    history.replaceState(history.state, '', previousURL)
    window._spq = []
    await installTracker()
    const ordinary = page.getByRole('dialog', { name: 'Live version' })
    await expect.element(ordinary).toBeVisible()
    await ordinary.getByRole('button', { name: 'Close' }).click()
  } finally {
    history.replaceState(history.state, '', previousURL)
    sessionStorage.removeItem('sph_f_ck_preview')
  }
})
