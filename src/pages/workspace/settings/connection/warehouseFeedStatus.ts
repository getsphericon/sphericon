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

/** The one state a table shows, by the same rule. One that is up to date shows none, only the time it has. */
export function tableStatus({
  state,
  stoppedAt,
  error,
}: SiteWarehouseFeedTable): 'stopped' | 'failing' | SiteWarehouseFeedTable['state'] {
  if (stoppedAt !== null) {
    return 'stopped'
  }
  return error === null ? state : 'failing'
}
