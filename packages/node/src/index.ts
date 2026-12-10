import { client } from './generated/external/client.gen.ts'
import { ApiVersion } from './generated/external/types.gen.ts'

export * from './generated/external/index.ts'

export interface SphericonConfig {
  /** Base URL of the external API, e.g. `https://api.sphericon.localhost` (no trailing slash). */
  baseUrl: string
  /** An API token of the Workspace, sent as `Authorization: Bearer <token>`. */
  token: string
}

/** The API version this SDK was generated against, the contract's latest (the last of `ApiVersion`). */
const apiVersion = Object.values(ApiVersion).at(-1)

/**
 * Points every SDK call (`eventsCreate`, `contactsCreate`, ...) at one API and token. Every call
 * names the API version the SDK was generated against in `Sphericon-Version`.
 */
export function configure({ baseUrl, token }: SphericonConfig): void {
  client.setConfig({ baseUrl, auth: token, headers: { 'Sphericon-Version': apiVersion } })
}
