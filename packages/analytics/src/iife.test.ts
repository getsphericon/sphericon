import { beforeEach, expect, test, vi } from 'vitest'

const { initTracking, getTrackerConsent, onTrackerConsentChange, setTrackerConsent, withVisitor } =
  vi.hoisted(() => ({
    initTracking:
      vi.fn<(config?: { collectKey: string; baseUrl: string }, scriptOrigin?: string) => void>(),
    getTrackerConsent: vi.fn<typeof import('./index.ts').getTrackerConsent>(),
    onTrackerConsentChange: vi.fn<typeof import('./index.ts').onTrackerConsentChange>(),
    setTrackerConsent: vi.fn<typeof import('./index.ts').setTrackerConsent>(),
    withVisitor: vi.fn<typeof import('./index.ts').withVisitor>(),
  }))

vi.mock('./index.ts', () => ({
  initTracking,
  getTrackerConsent,
  onTrackerConsentChange,
  setTrackerConsent,
  withVisitor,
}))

// iife.ts runs on import, so a unique query string re-executes it for every test.
let loads = 0
async function runIife(currentScript: unknown) {
  loads += 1
  Object.defineProperty(document, 'currentScript', { value: currentScript, configurable: true })
  await import(/* @vite-ignore */ `./iife.ts?load=${loads}`)
}

beforeEach(() => {
  initTracking.mockClear()
})

test('reads the collect key and url from the script tag data attributes', async () => {
  const script = document.createElement('script')
  script.src = 'https://forms.example/t.js'
  script.dataset.collectKey = 'ck_1'
  script.dataset.collectUrl = 'https://host'

  await runIife(script)

  expect(initTracking).toHaveBeenCalledWith(
    { collectKey: 'ck_1', baseUrl: 'https://host' },
    'https://forms.example',
  )
})

test('defaults the base url to empty when only the key is given', async () => {
  const script = document.createElement('script')
  script.dataset.collectKey = 'ck_1'

  await runIife(script)

  expect(initTracking).toHaveBeenCalledWith({ collectKey: 'ck_1', baseUrl: '' }, undefined)
})

test('leaves config to the _spq queue when the script has no key', async () => {
  await runIife(document.createElement('script'))
  await runIife(null)

  const calls = initTracking.mock.calls
  expect(calls).toEqual([
    [undefined, undefined],
    [undefined, undefined],
  ])
})

test('exposes consent and the hand-over to sites using the script tag', async () => {
  await runIife(null)

  expect(window.sphericon?.setTrackerConsent).toBe(setTrackerConsent)
  expect(window.sphericon?.getTrackerConsent).toBe(getTrackerConsent)
  expect(window.sphericon?.onTrackerConsentChange).toBe(onTrackerConsentChange)
  expect(window.sphericon?.withVisitor).toBe(withVisitor)
})
