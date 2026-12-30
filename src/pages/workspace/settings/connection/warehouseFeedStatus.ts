import type {
  SiteWarehouseFeedSettings,
  SiteWarehouseFeedTable,
} from '../../../../generated/site-orval/models.ts'

/** The one state a feed shows: the one a person must act on first wins (docs/standards/ui.md, "Status"). */
export function feedStatus({
  state,
  loading,
  tables,
}: SiteWarehouseFeedSettings): 'stopped' | 'failing' | 'paused' | 'loading' | 'on' {
  if (tables.some((table) => table.stoppedAt !== null)) {
    return 'stopped'
  }
  if (tables.some((table) => table.error !== null)) {
    return 'failing'
  }
  if (state === 'paused') {
    return 'paused'
  }
  return loading ? 'loading' : 'on'
}

/**
 * The one state a table shows, by the same rule. One that is up to date shows none, only the time it has. One is
 * `waiting` whose load of everything again is to start later.
 */
export function tableStatus({
  state,
  stoppedAt,
  error,
  nextLoadAt,
}: SiteWarehouseFeedTable): 'stopped' | 'failing' | 'waiting' | SiteWarehouseFeedTable['state'] {
  if (stoppedAt !== null) {
    return 'stopped'
  }
  if (error !== null) {
    return 'failing'
  }
  const later = nextLoadAt !== null && Date.parse(nextLoadAt) > Date.now()
  return state === 'again' && later ? 'waiting' : state
}
