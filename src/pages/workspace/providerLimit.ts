import type { SiteIntegrationConfig } from '../../generated/site/types.gen.ts'
import { zMaxPerDay, zMaxPerSecond } from '../../generated/site/zod.gen.ts'
import { boundsOf } from '../../utils/bounds.ts'

// The contract's bounds (TypeSpec -> zod) are the single source for the inputs' range.
export const PER_SECOND = boundsOf(zMaxPerSecond)
export const PER_DAY = boundsOf(zMaxPerDay)

// Whether an Integration must carry both values (ADR 0067): an SES one with its own endpoint is an
// SES-compatible service, which cannot report its limits. The server refuses it otherwise.
export function requiresProviderLimit(config: SiteIntegrationConfig): boolean {
  return config.kind === 'ses' && config.endpoint.trim() !== ''
}
