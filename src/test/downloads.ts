import { vi } from 'vitest'

// Records the name of each file the page saves through a DownloadTrigger, which clicks a hidden
// link to a blob from script, and keeps the browser from saving it. A test's own clicks go through
// the page (userEvent), never through the link's click method, so they are not caught here. The
// spy is restored after the test (restoreMocks).
export function recordDownloads(): string[] {
  const saved: string[] = []
  vi.spyOn(HTMLAnchorElement.prototype, 'click').mockImplementation(function save(
    this: HTMLAnchorElement,
  ) {
    saved.push(this.download)
  })
  return saved
}
