import { readFormContent } from './formClient.ts'
import type { formClient } from './formClient.ts'
import { isFormDocument } from './formDocument.ts'
import type { FormDocument } from './formDocument.ts'

const TIMEOUT_MS = 5000
const RETRY_MS = 1000

// Why the content did not load: the host refused the version or sent something else for it, it asked
// for fewer requests, or the request failed on the way.
type Failure = 'refused' | 'overloaded' | 'failed'

type Client = ReturnType<typeof formClient>
type FormVersion = Parameters<typeof readFormContent>[1]

async function request(client: Client, form: FormVersion): Promise<FormDocument | Failure> {
  const controller = new AbortController()
  const timeout = window.setTimeout(() => controller.abort(), TIMEOUT_MS)
  try {
    const { status, content } = await readFormContent(client, form, { signal: controller.signal })
    if (status === 429 || status === 503) {
      return 'overloaded'
    }
    if (status === 408 || status >= 500) {
      return 'failed'
    }
    return isFormDocument(content) ? content : 'refused'
  } catch {
    return 'failed'
  } finally {
    window.clearTimeout(timeout)
  }
}

// loadFormContent reads the content of a form that is due. A request that failed on the way is sent
// once more after about a second, while the form is still wanted; a longer outage waits for the next
// configuration, so the visitor's scrolling never sets the rate of requests.
export async function loadFormContent(
  client: Client,
  form: FormVersion,
  wanted: () => boolean,
): Promise<FormDocument | Failure> {
  const first = await request(client, form)
  if (first !== 'failed') {
    return first
  }
  // Spread over a second, so the pages that failed together do not ask again together.
  const delay = RETRY_MS * (0.5 + Math.random())
  await new Promise((resolve) => {
    window.setTimeout(resolve, delay)
  })
  return wanted() ? request(client, form) : first
}
