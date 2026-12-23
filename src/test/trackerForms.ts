// What the form tests set up on the page they run in.
import { http, HttpResponse } from 'msw'
import { onTestFinished, vi } from 'vitest'

const runtime = new URL('../../packages/analytics/src/formDisplay.ts', import.meta.url)

// The Form host's display script, served as the source under test.
export const formDisplayHandler = http.get(
  '/forms/display.js',
  () =>
    new HttpResponse(`export { createFormDisplay } from ${JSON.stringify(runtime.href)}`, {
      headers: { 'Content-Type': 'text/javascript' },
    }),
)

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
