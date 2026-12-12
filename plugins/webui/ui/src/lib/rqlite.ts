import type { RqliteConnection, RqliteResponse, RqliteStatementResult } from '../types/rqlite'

import { apiBasePath, fetchJSON } from './api'

export async function getRqliteConnection() {
  const connection = await fetchJSON<RqliteConnection>('/storage/rqlite')
  if (!connection.available || !connection.addresses.length) {
    throw new Error('rqlite is not configured for this NCP instance.')
  }
  return connection
}

export async function rqliteRequest(path: string, init?: RequestInit) {
  await getRqliteConnection()
  const normalizedPath = path.startsWith('/') ? path : `/${path}`
  return fetch(`${apiBasePath()}/storage/rqlite/proxy${normalizedPath}`, init)
}

export async function rqliteJSON<T>(path: string, init?: RequestInit): Promise<T> {
  const response = await rqliteRequest(path, {
    ...init,
    headers: {
      Accept: 'application/json',
      ...init?.headers,
    },
  })
  const text = await response.text()
  let data: (T & { error?: string }) | null = null
  try {
    data = JSON.parse(text) as T & { error?: string }
  } catch {
    // The error below includes the HTTP response when rqlite returned plain text.
  }
  if (!response.ok || !data || data.error) {
    throw new Error(data?.error || text.trim() || `rqlite request failed with HTTP ${response.status}`)
  }
  return data
}

export async function runRqliteStatements(path: string, statements: string[], init?: RequestInit) {
  return rqliteJSON<RqliteResponse>(path, {
    ...init,
    method: 'POST',
    headers: { 'Content-Type': 'application/json', ...init?.headers },
    body: JSON.stringify(statements),
  })
}

export function statementRows(result?: RqliteStatementResult) {
  if (!result) return []
  if (result.rows) return result.rows
  const columns = result.columns || []
  return (result.values || []).map((values) =>
    Object.fromEntries(columns.map((column, index) => [column, values[index]])),
  )
}

export function resultColumns(result: RqliteStatementResult) {
  return result.columns || (result.rows?.[0] ? Object.keys(result.rows[0]) : [])
}

function csvCell(value: unknown) {
  if (value === null || value === undefined) return 'NULL'
  const text = formatRqliteValue(value)
  return /[",\r\n]/.test(text) || text === 'NULL' || text === '' ? `"${text.replace(/"/g, '""')}"` : text
}

export function resultCSV(result: RqliteStatementResult) {
  const columns = resultColumns(result)
  const lines = [columns.map(csvCell).join(',')]
  for (const row of statementRows(result)) {
    lines.push(columns.map((column) => csvCell(row[column])).join(','))
  }
  return lines.join('\r\n')
}

export function resultJSON(result: RqliteStatementResult) {
  return JSON.stringify(statementRows(result), null, 2)
}

export function formatRqliteValue(value: unknown) {
  if (value === null || value === undefined) return 'NULL'
  if (typeof value === 'object') return JSON.stringify(value)
  return String(value)
}
