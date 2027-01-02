import { onTestFinished, vi } from 'vitest'

// A browser on another host than the test page's: it refuses a cookie for a suffix many sites share.
export function refuseCookiesFor(suffix: RegExp): void {
  let cookies = ''
  const write = vi.spyOn(document, 'cookie', 'set').mockImplementation((cookie) => {
    cookies = suffix.test(cookie) ? cookies : cookie
  })
  const read = vi.spyOn(document, 'cookie', 'get').mockImplementation(() => cookies)
  onTestFinished(() => {
    write.mockRestore()
    read.mockRestore()
  })
}
