<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useRoute } from 'vue-router'

import {
  formatRqliteValue,
  resultColumns,
  resultCSV,
  resultJSON,
  runRqliteStatements,
  statementRows,
} from '../../lib/rqlite'
import { recordRqliteQueryError } from '../../lib/rqliteMetrics'
import type { RqliteStatementResult } from '../../types/rqlite'

const historyKey = 'ncp_rqlite_query_history'
const route = useRoute()
const sql = ref('SELECT * FROM ncp_rqlite_nodes;')
const level = ref('weak')
const freshness = ref('')
const strictFreshness = ref(false)
const loading = ref(false)
const error = ref('')
const results = ref<RqliteStatementResult[]>([])
const history = ref<string[]>(readHistory())
const copyStatus = ref<Record<string, string>>({})

const showFreshness = computed(() => level.value === 'none')

function readHistory() {
  try {
    return JSON.parse(localStorage.getItem(historyKey) || '[]') as string[]
  } catch {
    return []
  }
}

function saveHistory(statement: string) {
  history.value = [statement, ...history.value.filter((item) => item !== statement)].slice(0, 20)
  localStorage.setItem(historyKey, JSON.stringify(history.value))
}

async function copyText(text: string) {
  try {
    if (navigator.clipboard?.writeText) {
      await navigator.clipboard.writeText(text)
      return
    }
  } catch {
    // Fall through for browsers that block the Clipboard API in this context.
  }

  const textarea = document.createElement('textarea')
  textarea.value = text
  textarea.readOnly = true
  textarea.style.position = 'fixed'
  textarea.style.opacity = '0'
  document.body.appendChild(textarea)
  textarea.select()
  const copied = document.execCommand?.('copy') ?? false
  textarea.remove()
  if (!copied) throw new Error('Copy is not supported in this browser context.')
}

async function copyResult(result: RqliteStatementResult, resultIndex: number, format: 'csv' | 'json') {
  const key = `${resultIndex}:${format}`
  try {
    await copyText(format === 'csv' ? resultCSV(result) : resultJSON(result))
    copyStatus.value[key] = 'Copied!'
  } catch {
    copyStatus.value[key] = 'Copy failed'
  }
  window.setTimeout(() => delete copyStatus.value[key], 1500)
}

function copyLabel(resultIndex: number, format: 'csv' | 'json') {
  return copyStatus.value[`${resultIndex}:${format}`] || `Copy ${format.toUpperCase()}`
}

async function execute() {
  const statement = sql.value.trim()
  if (!statement) return
  loading.value = true
  error.value = ''
  results.value = []
  saveHistory(statement)
  const params = new URLSearchParams({ timings: '' })
  if (level.value !== 'weak') params.set('level', level.value)
  if (showFreshness.value && freshness.value.trim()) params.set('freshness', freshness.value.trim())
  if (showFreshness.value && strictFreshness.value) params.set('freshness_strict', '')
  try {
    const response = await runRqliteStatements(`/db/request?${params.toString()}`, [statement])
    results.value = response.results || []
    const statementErrors = results.value.filter((result) => result.error).length
    if (statementErrors) recordRqliteQueryError(statementErrors)
  } catch (err) {
    recordRqliteQueryError()
    error.value = err instanceof Error ? err.message : 'Query failed.'
  } finally {
    loading.value = false
  }
}

function onEditorKeydown(event: KeyboardEvent) {
  if ((event.ctrlKey || event.metaKey) && event.key === 'Enter') {
    event.preventDefault()
    void execute()
  }
}

function clearHistory() {
  history.value = []
  localStorage.removeItem(historyKey)
}

onMounted(() => {
  if (typeof route.query.sql !== 'string') return
  sql.value = route.query.sql
  if (route.query.run === '1') void execute()
})
</script>

<template>
  <div class="rqlite-page" data-testid="rqlite-query-page">
    <header class="rqlite-header">
      <div>
        <div class="eyebrow">STORAGE / RQLITE</div>
        <h1>Query</h1>
        <p>Execute SQL on the configured rqlite cluster.</p>
      </div>
    </header>

    <v-card variant="outlined" class="query-editor">
      <v-card-text>
        <v-textarea
          v-model="sql"
          label="SQL"
          rows="6"
          auto-grow
          variant="outlined"
          spellcheck="false"
          @keydown="onEditorKeydown"
        />
        <div class="query-toolbar">
          <v-btn color="primary" prepend-icon="mdi-play" :loading="loading" @click="execute">Execute</v-btn>
          <v-select
            v-model="level"
            label="Consistency"
            :items="['weak', 'linearizable', 'none', 'strong']"
            density="compact"
            variant="outlined"
            hide-details
          />
          <v-text-field
            v-if="showFreshness"
            v-model="freshness"
            label="Freshness"
            placeholder="5s"
            density="compact"
            variant="outlined"
            hide-details
          />
          <v-checkbox v-if="showFreshness" v-model="strictFreshness" label="Strict" density="compact" hide-details />
        </div>
      </v-card-text>
    </v-card>

    <div v-if="history.length" class="history-row">
      <div class="section-heading">
        <h2>Recent queries</h2>
        <v-btn size="small" variant="text" @click="clearHistory">Clear</v-btn>
      </div>
      <div class="history-items">
        <button v-for="item in history" :key="item" type="button" @click="sql = item">{{ item }}</button>
      </div>
    </div>

    <v-alert v-if="error" type="error" variant="tonal" title="Query failed" :text="error" />
    <section v-if="results.length" class="query-results">
      <div class="section-heading">
        <h2>Results</h2>
        <span>{{ results.length }} statement{{ results.length === 1 ? '' : 's' }}</span>
      </div>
      <v-card v-for="(result, resultIndex) in results" :key="resultIndex" variant="outlined" class="query-result-card">
        <v-alert v-if="result.error" type="error" variant="tonal" :text="result.error" />
        <template v-else-if="statementRows(result).length">
          <div class="result-toolbar">
            <span>{{ statementRows(result).length }} rows · {{ resultColumns(result).length }} columns</span>
            <div class="result-export-actions">
              <v-btn
                size="small"
                variant="text"
                prepend-icon="mdi-content-copy"
                :aria-label="`Copy statement ${resultIndex + 1} result as CSV`"
                @click="copyResult(result, resultIndex, 'csv')"
              >
                {{ copyLabel(resultIndex, 'csv') }}
              </v-btn>
              <v-btn
                size="small"
                variant="text"
                prepend-icon="mdi-code-json"
                :aria-label="`Copy statement ${resultIndex + 1} result as JSON`"
                @click="copyResult(result, resultIndex, 'json')"
              >
                {{ copyLabel(resultIndex, 'json') }}
              </v-btn>
            </div>
          </div>
          <div class="result-table-wrap" tabindex="0">
            <v-table class="result-table" density="compact"
              ><thead>
                <tr>
                  <th v-for="column in resultColumns(result)" :key="column">{{ column }}</th>
                </tr>
              </thead>
              <tbody>
                <tr v-for="(row, rowIndex) in statementRows(result)" :key="rowIndex">
                  <td v-for="column in resultColumns(result)" :key="column">{{ formatRqliteValue(row[column]) }}</td>
                </tr>
              </tbody></v-table
            >
          </div>
        </template>
        <v-card-text v-else class="write-result"
          ><span>Rows affected</span><strong>{{ result.rows_affected ?? 0 }}</strong
          ><span>Last insert ID</span><strong>{{ result.last_insert_id ?? '-' }}</strong></v-card-text
        >
        <v-card-text v-if="result.time" class="timing">{{ result.time.toFixed(6) }} s</v-card-text>
      </v-card>
    </section>
  </div>
</template>
