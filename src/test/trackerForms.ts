// What the form tests set up on the page they run in.
import { http, HttpResponse } from 'msw'
import { onTestFinished, vi } from 'vitest'

import type { PublicForm } from '../../packages/analytics/src/formDisplay.ts'
import { formTestDocument } from '../../packages/analytics/src/formTestDocument.ts'
import { getSphericonFormAPI } from '../../packages/analytics/src/generated/forms/client.ts'
import type {
  FormConfigReadParams,
  FormContentReadParams,
} from '../../packages/analytics/src/generated/forms/models.ts'
import { answerOf, inTurn } from './answers.ts'

const runtime = new URL('../../packages/analytics/src/formDisplay.ts', import.meta.url)

// The Form host's display script, served as the source under test.
export const formDisplayHandler = http.get(
  '/forms/display.js',
  () =>
    new HttpResponse(`export { createFormDisplay } from ${JSON.stringify(runtime.href)}`, {
      headers: { 'Content-Type': 'text/javascript' },
    }),
)

const formHostApi = getSphericonFormAPI()

// The addresses at which the tracker reads the Form host's configuration and a form's content.
export function formConfigUrl(params: FormConfigReadParams): string {
  return new URL(formHostApi.getFormConfigReadUrl(params), location.origin).href
}
export function formContentUrl(params: FormContentReadParams): string {
  return new URL(formHostApi.getFormContentReadUrl(params), location.origin).href
}

type ConfigAnswer = (config: Response) => Response | Promise<Response>

// The Form host with popups that open at once, named `Offer <id>`, the first of `ids` first. Each refresh
// of the configuration is answered by the next of `refreshes`, given the live configuration.
export function popupHost(ids: string[], ...refreshes: ConfigAnswer[]) {
  return formHost(
    ids.map((id) => ({ id, rules: { showPopupDirectly: true } })),
    ...refreshes,
  )
}

type HostedForm = Pick<PublicForm, 'id'> & Partial<PublicForm>

// The same host with the forms given: a popup for everyone, where a form does not say otherwise.
export function formHost(hosted: HostedForm[], ...refreshes: ConfigAnswer[]) {
  const forms = hosted.map((form, index) => ({
    version: form.id,
    audience: 'everyone',
    format: 'popup',
    publishedAt: new Date(Date.UTC(2026, 11, 28 - index)).toISOString(),
    requireVerifiedAddress: false,
    rules: {},
    ...form,
  }))
  const config = () => HttpResponse.json({ requireTrackerConsent: true, sites: [], forms })
  const answers = new Map<RequestCache, () => Response | Promise<Response>>([
    ['default', config],
    ['no-cache', inTurn(...refreshes.map((answer) => async () => answer(config())))],
  ])
  return [
    http.get('/forms/config', async ({ request }) => answerOf(answers, request.cache)()),
    formDisplayHandler,
    http.get('/forms/content', ({ request }) => {
      const query = new URL(request.url).searchParams
      const id = query.get('id')
      return HttpResponse.json({
        id,
        version: query.get('version'),
        content: formTestDocument(`Offer ${id}`),
      })
    }),
    http.get('/forms/challenge', () => new HttpResponse(null, { status: 503 })),
  ]
}

// Makes the browser report a fine pointer (a desktop) or a coarse one until the test ends.
export function stubPointer(fine: boolean) {
  const pointer = matchMedia('(hover: hover) and (pointer: fine)')
  const matches = vi.spyOn(pointer, 'matches', 'get').mockReturnValue(fine)
  const media = vi.spyOn(window, 'matchMedia').mockReturnValue(pointer)
  onTestFinished(() => {
    media.mockRestore()
    matches.mockRestore()
  })
  return matches
}

export function testMount(): HTMLDivElement {
  const mount = document.createElement('div')
  document.body.append(mount)
  onTestFinished(() => mount.remove())
  return mount
}
