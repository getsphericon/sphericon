// The frontend tests run in CI inside the Playwright image (.github/workflows/ci.yml, test-frontend,
// and nightly.yml, frontend-coverage), which ships the browser and the system libraries of one
// Playwright release. This checks that every such image is the release package.json pins, so an
// upgrade of the package fails here until the images follow it, instead of testing with a browser
// the package did not ship with.
import { readFileSync } from 'node:fs'

import { z } from 'zod'

const workflows = ['.github/workflows/ci.yml', '.github/workflows/nightly.yml']

const manifest = z
  .object({ devDependencies: z.object({ playwright: z.string() }) })
  .parse(JSON.parse(readFileSync('package.json', 'utf8')))
const pinned = manifest.devDependencies.playwright
if (!/^\d+\.\d+\.\d+$/.test(pinned)) {
  process.stderr.write(`error: package.json pins playwright to an exact version, not ${pinned}\n`)
  process.exit(1)
}

for (const workflow of workflows) {
  const images = [
    ...readFileSync(workflow, 'utf8').matchAll(
      /mcr\.microsoft\.com\/playwright:v([^@\s-]+)(?:-[^@\s]*)?@sha256:[0-9a-f]{64}/g,
    ),
  ].map((m) => m[1])
  if (images.length === 0) {
    process.stderr.write(`error: ${workflow} names no Playwright image pinned by a digest\n`)
    process.exit(1)
  }
  const stale = images.filter((version) => version !== pinned)
  if (stale.length > 0) {
    process.stderr.write(
      `error: ${workflow} runs the Playwright image ${stale.join(', ')}, package.json pins ${pinned}: ` +
        `set the image to v${pinned}-noble and its digest ` +
        `(the Docker-Content-Digest of https://mcr.microsoft.com/v2/playwright/manifests/v${pinned}-noble)\n`,
    )
    process.exit(1)
  }
}
