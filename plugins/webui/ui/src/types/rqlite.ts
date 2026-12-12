export type RqliteConnection = {
  available: boolean
  addresses: string[]
  database: string
  user: string
  consistency: string
  timeout: string
}

export type RqliteStatementResult = {
  columns?: string[]
  types?: string[] | Record<string, string>
  values?: unknown[][]
  rows?: Record<string, unknown>[]
  rows_affected?: number
  last_insert_id?: number
  time?: number
  error?: string
}

export type RqliteResponse = {
  results?: RqliteStatementResult[]
  error?: string
  time?: number
}

export type RqliteNode = {
  id: string
  apiAddress: string
  raftAddress: string
  reachable: boolean
  leader: boolean
}

export type RqliteSchemaColumn = {
  name: string
  type: string
  notNull: boolean
  defaultValue: unknown
  primaryKey: boolean
}

export type RqliteSchemaTable = {
  name: string
  sql: string
  columns: RqliteSchemaColumn[]
}

export type RqliteSchemaObject = {
  name: string
  type: string
  tableName: string
  sql: string
}
