<script setup lang="ts">
import { computed, ref } from 'vue'

import { rqliteRequest } from '../../lib/rqlite'
import { recordRqliteOperation } from '../../lib/rqliteMetrics'

const format = ref('')
const tables = ref('')
const vacuum = ref(false)
const compress = ref(false)
const noLeader = ref(false)
const loading = ref(false)
const message = ref('')
const error = ref('')

const formatOptions = [
  { title: 'SQLite (WAL mode)', value: '' },
  { title: 'SQLite (DELETE mode)', value: 'delete' },
  { title: 'SQL text dump', value: 'sql' },
]
const filename = computed(
  () => `rqlite-backup.${format.value === 'sql' ? 'sql' : 'sqlite3'}${compress.value ? '.gz' : ''}`,
)

async function download() {
  loading.value = true
  message.value = ''
  error.value = ''
  const params = new URLSearchParams()
  if (format.value) params.set('fmt', format.value)
  if (format.value === 'sql' && tables.value.trim()) params.set('tables', tables.value.trim())
  if (vacuum.value) params.set('vacuum', '')
  if (compress.value) params.set('compress', '')
  if (noLeader.value) params.set('noleader', '')
  try {
    const response = await rqliteRequest(`/db/backup?${params.toString()}`)
    if (!response.ok) throw new Error((await response.text()) || `HTTP ${response.status}`)
    const url = URL.createObjectURL(await response.blob())
    const link = document.createElement('a')
    link.href = url
    link.download = filename.value
    link.click()
    URL.revokeObjectURL(url)
    recordRqliteOperation('backup', 'total')
    if (noLeader.value) recordRqliteOperation('backup', 'warnings')
    message.value = 'Backup downloaded successfully.'
  } catch (err) {
    recordRqliteOperation('backup', 'errors')
    error.value = err instanceof Error ? err.message : 'Backup failed.'
  } finally {
    loading.value = false
  }
}
</script>

<template>
  <div class="rqlite-page" data-testid="rqlite-backup-page">
    <header class="rqlite-header">
      <div>
        <div class="eyebrow">STORAGE / RQLITE</div>
        <h1>Backup</h1>
        <p>Download a consistent database snapshot from rqlite.</p>
      </div>
    </header>
    <v-card variant="outlined" class="form-panel"
      ><v-card-text>
        <v-select v-model="format" label="Format" :items="formatOptions" variant="outlined" />
        <v-text-field
          v-if="format === 'sql'"
          v-model="tables"
          label="Tables"
          placeholder="users,customers"
          variant="outlined"
        />
        <div class="option-grid">
          <v-checkbox v-model="vacuum" label="Vacuum" hide-details /><v-checkbox
            v-model="compress"
            label="Compress (gzip)"
            hide-details
          /><v-checkbox v-model="noLeader" label="From this node" hide-details />
        </div>
        <div class="form-actions">
          <v-btn color="primary" prepend-icon="mdi-download" :loading="loading" @click="download"
            >Download {{ filename }}</v-btn
          >
        </div>
      </v-card-text></v-card
    >
    <v-alert v-if="message" type="success" variant="tonal" :text="message" /><v-alert
      v-if="error"
      type="error"
      variant="tonal"
      title="Backup failed"
      :text="error"
    />
  </div>
</template>
