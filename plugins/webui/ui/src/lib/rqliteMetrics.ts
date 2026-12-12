import type { ResourceStats, StorageOverview } from '../types/dashboard'

import { runRqliteStatements, statementRows } from './rqlite'

type OperationKind = 'backup' | 'restore'
type MetricField = keyof ResourceStats

const metricsKey = 'ncp_rqlite_operation_metrics'
const queryHistoryKey = 'ncp_rqlite_query_history'
const schemaQuery = `SELECT m.name AS table_name, p.pk FROM sqlite_master m LEFT JOIN pragma_table_info(m.name) p WHERE m.type = 'table' ORDER BY m.name, p.cid`

const emptyStats = (): ResourceStats => ({ total: 0, warnings: 0, errors: 0 })

function readOperationMetrics(): Record<OperationKind, ResourceStats> {
  try {
    const stored = JSON.parse(localStorage.getItem(metricsKey) || '{}') as Partial<Record<OperationKind, ResourceStats>>
    return {
      backup: { ...emptyStats(), ...stored.backup },
      restore: { ...emptyStats(), ...stored.restore },
    }
  } catch {
    return { backup: emptyStats(), restore: emptyStats() }
  }
}

export function recordRqliteOperation(kind: OperationKind, field: MetricField) {
  try {
    const metrics = readOperationMetrics()
    metrics[kind][field] += 1
    localStorage.setItem(metricsKey, JSON.stringify(metrics))
  } catch {
    // Metrics must never change the outcome of a database operation.
  }
}

function readQueryHistory() {
  try {
    return JSON.parse(localStorage.getItem(queryHistoryKey) || '[]') as string[]
  } catch {
    return []
  }
}

function isWriteStatement(statement: string) {
  return /^\s*(insert|update|delete|replace|create|alter|drop|truncate|vacuum|reindex|attach|detach)\b/i.test(statement)
}

export async function loadRqliteStorageOverview(): Promise<StorageOverview> {
  const operationMetrics = readOperationMetrics()
  const history = readQueryHistory()
  let schema = emptyStats()
  const controller = new AbortController()
  const timeout = window.setTimeout(() => controller.abort(), 5000)

  try {
    const response = await runRqliteStatements('/db/query?associative', [schemaQuery], { signal: controller.signal })
    const result = response.results?.[0]
    if (result?.error) {
      schema.errors = 1
    } else {
      const tables = new Map<string, boolean>()
      for (const row of statementRows(result)) {
        const tableName = String(row.table_name || '')
        if (!tableName) continue
        tables.set(tableName, tables.get(tableName) || false || Boolean(row.pk))
      }
      schema = {
        total: tables.size,
        warnings: [...tables.values()].filter((hasPrimaryKey) => !hasPrimaryKey).length,
        errors: 0,
      }
    }
  } catch {
    schema.errors = 1
  } finally {
    window.clearTimeout(timeout)
  }

  return {
    schema,
    query: {
      total: history.length,
      warnings: history.filter(isWriteStatement).length,
      errors: Number(localStorage.getItem('ncp_rqlite_query_errors') || '0'),
    },
    backup: operationMetrics.backup,
    restore: operationMetrics.restore,
  }
}

export function recordRqliteQueryError(count = 1) {
  try {
    const current = Number(localStorage.getItem('ncp_rqlite_query_errors') || '0')
    localStorage.setItem('ncp_rqlite_query_errors', String(current + count))
  } catch {
    // Query execution must not depend on browser storage availability.
  }
}
