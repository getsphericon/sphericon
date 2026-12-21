import { ApiVersion } from './generated/external/models.ts'

export interface SphericonConfig {
  /** Base URL of the external API, e.g. `https://sphericon.localhost/api`. */
  baseUrl: string
  /** An API token of the Workspace, sent as `Authorization: Bearer <token>`. */
  token: string
}

/** The latest version is the last value in the contract's ApiVersion enum. */
export const externalConfig = {
  baseUrl: '',
  token: '',
  version: Object.values(ApiVersion).at(-1),
}

/**
 * Points every SDK call (`eventsCreate`, `contactsCreate`, ...) at one API and token. Every call
 * names the API version the SDK was generated against in `Sphericon-Version`.
 */
export function configure({ baseUrl, token }: SphericonConfig): void {
  externalConfig.baseUrl = baseUrl.replace(/\/$/u, '')
  externalConfig.token = token
}
