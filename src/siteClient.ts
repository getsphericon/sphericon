import { client } from './generated/site/client.gen.ts'
import { zSiteError } from './generated/site/zod.gen.ts'

export function configureSiteClient() {
  client.setConfig({ baseUrl: '/site' })

  // Keep the response status available to the console while using the Site body as the validation result.
  client.interceptors.error.use((error, response) => {
    if (!response || response.ok) {
      return error
    }
    const parsed = zSiteError.safeParse(error)
    return { ...(parsed.success ? parsed.data : { fields: {} }), status: response.status }
  })
}
