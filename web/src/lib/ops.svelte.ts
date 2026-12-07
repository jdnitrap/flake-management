import {
  api,
  BACKEND_UPDATING,
  type EvalStatJob,
  type FleetFreshness,
  type OpsHealth,
  type MaintenanceStatus,
} from './api'
import { app } from './state.svelte'

/** Shared fleet freshness, tags, and ops probes for Health / Machines / TopBar. */
export const ops = $state({
  freshness: null as FleetFreshness | null | undefined, // undefined = not loaded
  tags: {} as Record<string, string[]>,
  evalStats: null as EvalStatJob[] | null | undefined,
  health: null as OpsHealth | null | undefined,
  maintenance: null as MaintenanceStatus | null | undefined,
  error: '',
  stub: false,
  loading: false,
})

let loadedOnce = false

export async function loadOps(force = false) {
  if (ops.loading) return
  if (loadedOnce && !force) return
  ops.loading = true
  ops.error = ''
  try {
    const [freshness, tags, evalStats, health, maintenance] = await Promise.all([
      api.fleetFreshness(),
      api.hostTags(),
      api.evalStats(),
      api.opsHealth(),
      api.maintenance(),
    ])
    ops.freshness = freshness
    ops.tags = tags ?? {}
    ops.evalStats = evalStats
    ops.health = health
    ops.maintenance = maintenance
    if (maintenance && app.info) {
      app.info.maintenanceActive = !!maintenance.active
    }
    ops.stub = freshness === null && tags === null && evalStats === null && health === null && maintenance === null
    loadedOnce = true
  } catch (e) {
    ops.error = e instanceof Error ? e.message : String(e)
  } finally {
    ops.loading = false
  }
}

export function freshnessOf(host: string) {
  return ops.freshness?.hosts.find((h) => h.name === host)
}

export function tagsOf(host: string): string[] {
  return ops.tags[host] ?? []
}

export function substitutersHint(): string[] {
  try {
    const raw = localStorage.getItem('nixmgr.substituters')
    if (!raw) return []
    const parsed = JSON.parse(raw) as unknown
    if (Array.isArray(parsed)) return parsed.filter((x): x is string => typeof x === 'string')
    if (typeof parsed === 'string' && parsed.trim()) return parsed.split(/[\s,]+/).filter(Boolean)
  } catch {
    /* ignore */
  }
  return []
}

export function saveSubstitutersHint(urls: string[]) {
  try {
    localStorage.setItem('nixmgr.substituters', JSON.stringify(urls))
  } catch {
    /* ignore */
  }
}

export { BACKEND_UPDATING }
