import { ApiVersion } from './generated/external/models.ts'

export interface SphericonConfig {
  /** An API token of the Workspace, sent as `Authorization: Bearer <token>`. */
  token: string
  /**
   * The API URL of an instance you host yourself, such as `https://crm.example.com/api`. Without it
   * every call goes to `https://api.sphericon.app`.
   */
  baseUrl?: string
}

/** The contract's production server. */
const PRODUCTION_URL = 'https://api.sphericon.app'

/** The latest version is the last value in the contract's ApiVersion enum. */
export const externalConfig = {
  baseUrl: PRODUCTION_URL,
  token: '',
  version: Object.values(ApiVersion).at(-1),
}

/**
 * Gives every SDK call (`eventsCreate`, `contactsCreate`, ...) its token and, for an instance of your
 * own, its API URL. Every call
 * names the API version the SDK was generated against in `Sphericon-Version`.
 */
export function configure({ token, baseUrl = PRODUCTION_URL }: SphericonConfig): void {
  externalConfig.baseUrl = baseUrl.replace(/\/$/u, '')
  externalConfig.token = token
}
