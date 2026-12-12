<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'

import { runRqliteStatements, statementRows } from '../../lib/rqlite'
import type { RqliteSchemaTable } from '../../types/rqlite'

const tablesQuery = `SELECT m.name AS table_name, m.sql AS table_sql, p.name AS column_name, p.type, p."notnull" AS not_null, p.dflt_value, p.pk FROM sqlite_master m JOIN pragma_table_info(m.name) p WHERE m.type = 'table' ORDER BY m.name, p.cid`
const router = useRouter()
const loading = ref(false)
const error = ref('')
const search = ref('')
const tables = ref<RqliteSchemaTable[]>([])
const expandedTables = ref<string[]>([])
const countRows = ref(localStorage.getItem('ncp_rqlite_schema_count_rows') === 'true')
const rowCounts = ref<Record<string, string>>({})
let initialized = false

const filteredTables = computed(() => {
  const query = search.value.trim().toLowerCase()
  return query ? tables.value.filter((table) => table.name.toLowerCase().includes(query)) : tables.value
})

async function load() {
  loading.value = true
  error.value = ''
  try {
    const response = await runRqliteStatements('/db/query?associative', [tablesQuery])
    const tableRows = statementRows(response.results?.[0])
    const grouped = new Map<string, RqliteSchemaTable>()
    tableRows.forEach((row) => {
      const name = String(row.table_name)
      if (!grouped.has(name)) grouped.set(name, { name, sql: String(row.table_sql || ''), columns: [] })
      grouped.get(name)?.columns.push({
        name: String(row.column_name),
        type: String(row.type || ''),
        notNull: Boolean(row.not_null),
        defaultValue: row.dflt_value,
        primaryKey: Boolean(row.pk),
      })
    })
    tables.value = [...grouped.values()]
    const tableNames = tables.value.map((table) => table.name)
    if (!initialized) {
      expandedTables.value = [...tableNames]
      initialized = true
    } else {
      expandedTables.value = expandedTables.value.filter((name) => tableNames.includes(name))
    }
    rowCounts.value = countRows.value ? await loadRowCounts(tableNames) : {}
  } catch (err) {
    error.value = err instanceof Error ? err.message : 'Unable to load schema.'
  } finally {
    loading.value = false
  }
}

function quoteIdentifier(name: string) {
  return `"${name.replace(/"/g, '""')}"`
}

async function loadRowCounts(tableNames: string[]) {
  if (!tableNames.length) return {}
  try {
    const queries = tableNames.map((name) => `SELECT COUNT(*) FROM ${quoteIdentifier(name)}`)
    const response = await runRqliteStatements('/db/query?level=none', queries)
    const counts: Record<string, string> = {}
    response.results?.forEach((result, index) => {
      if (result.error || index >= tableNames.length) return
      const row = statementRows(result)[0]
      const value = row ? Object.values(row)[0] : undefined
      if (value !== undefined && value !== null) counts[tableNames[index]] = String(value)
    })
    return counts
  } catch {
    return {}
  }
}

function formatRowCount(value: string) {
  const number = Number(value)
  return Number.isSafeInteger(number) ? number.toLocaleString() : value
}

function expandAll() {
  expandedTables.value = filteredTables.value.map((table) => table.name)
}

function collapseAll() {
  expandedTables.value = []
}

function setCountRows(value: boolean | null) {
  countRows.value = Boolean(value)
  localStorage.setItem('ncp_rqlite_schema_count_rows', String(countRows.value))
  void load()
}

function previewRows(tableName: string) {
  const quotedName = tableName.replace(/"/g, '""')
  const statement = `SELECT *\nFROM "${quotedName}"\nLIMIT 100;`
  void router.push({ name: 'storage-rqlite-query', query: { sql: statement, run: '1' } })
}

onMounted(load)
</script>

<template>
  <div class="rqlite-page" data-testid="rqlite-schema-page">
    <header class="rqlite-header">
      <div>
        <div class="eyebrow">STORAGE / RQLITE</div>
        <h1>Schema</h1>
        <p>Tables and columns from SQLite metadata.</p>
      </div>
      <v-btn prepend-icon="mdi-refresh" variant="outlined" :loading="loading" @click="load">Refresh</v-btn>
    </header>
    <v-alert v-if="error" type="warning" variant="tonal" title="Schema request failed" :text="error" />
    <v-text-field
      v-model="search"
      label="Filter tables"
      prepend-inner-icon="mdi-magnify"
      clearable
      variant="outlined"
      hide-details
    />

    <section class="schema-tables">
      <div class="section-heading">
        <h2>Tables</h2>
        <span>{{ filteredTables.length }}</span>
      </div>
      <div class="schema-actions">
        <v-btn
          size="small"
          variant="outlined"
          prepend-icon="mdi-unfold-more-horizontal"
          aria-label="Expand all tables"
          @click="expandAll"
        >
          Expand all
        </v-btn>
        <v-btn
          size="small"
          variant="outlined"
          prepend-icon="mdi-unfold-less-horizontal"
          aria-label="Collapse all tables"
          @click="collapseAll"
        >
          Collapse all
        </v-btn>
        <v-checkbox
          :model-value="countRows"
          label="Count rows"
          aria-label="Count table rows"
          density="compact"
          hide-details
          :disabled="loading"
          @update:model-value="setCountRows"
        />
      </div>
      <v-expansion-panels v-model="expandedTables" multiple variant="accordion">
        <v-expansion-panel v-for="table in filteredTables" :key="table.name" :value="table.name">
          <v-expansion-panel-title>
            <strong>{{ table.name }}</strong
            ><span class="schema-kind">table</span
            ><span class="muted">
              {{ table.columns.length }} columns
              <template v-if="rowCounts[table.name] !== undefined">
                · {{ formatRowCount(rowCounts[table.name]) }} rows
              </template>
            </span>
            <v-spacer />
            <v-btn
              icon="mdi-eye-outline"
              size="small"
              variant="text"
              title="Preview first 100 rows"
              :aria-label="`Preview first 100 rows from ${table.name}`"
              @click.stop="previewRows(table.name)"
            />
          </v-expansion-panel-title>
          <v-expansion-panel-text>
            <v-table density="compact">
              <thead>
                <tr>
                  <th>Column</th>
                  <th>Type</th>
                  <th>Not Null</th>
                  <th>Default</th>
                </tr>
              </thead>
              <tbody>
                <tr v-for="column in table.columns" :key="column.name">
                  <td :class="{ 'primary-key-column': column.primaryKey }">
                    {{ column.name }}
                    <span v-if="column.primaryKey" class="primary-key-icon" title="Primary key">🔑</span>
                  </td>
                  <td>{{ column.type || '-' }}</td>
                  <td class="schema-center">{{ column.notNull ? '✓' : '—' }}</td>
                  <td class="schema-center" :class="{ 'null-value': column.defaultValue == null && !column.notNull }">
                    {{ column.defaultValue ?? (column.notNull ? '—' : 'NULL') }}
                  </td>
                </tr>
              </tbody>
            </v-table>
            <pre v-if="table.sql" class="sql-view">{{ table.sql }}</pre>
          </v-expansion-panel-text>
        </v-expansion-panel>
      </v-expansion-panels>
    </section>
  </div>
</template>
