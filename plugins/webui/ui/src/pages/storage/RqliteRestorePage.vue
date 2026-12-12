<script setup lang="ts">
import { computed, ref } from 'vue'

import { rqliteJSON, rqliteRequest } from '../../lib/rqlite'
import { recordRqliteOperation } from '../../lib/rqliteMetrics'

type NodeInfo = { id: string | number }

const file = ref<File | null>(null)
const fileKind = ref<'sqlite' | 'sql' | ''>('')
const nodeCount = ref(0)
const loading = ref(false)
const progress = ref(0)
const error = ref('')
const message = ref('')

const method = computed(() => {
  if (fileKind.value === 'sql') return { endpoint: '/db/load', contentType: 'text/plain', label: 'load (SQL dump)' }
  if (fileKind.value === 'sqlite' && nodeCount.value === 1)
    return { endpoint: '/boot', contentType: 'application/octet-stream', label: 'boot (single node)' }
  return { endpoint: '/db/load', contentType: 'application/octet-stream', label: 'load (cluster)' }
})

function formatBytes(size: number) {
  if (size < 1024) return `${size} B`
  if (size < 1024 * 1024) return `${(size / 1024).toFixed(1)} KB`
  return `${(size / 1024 / 1024).toFixed(1)} MB`
}

async function selectFile(selected?: File) {
  file.value = selected || null
  error.value = ''
  message.value = ''
  if (!selected) {
    fileKind.value = ''
    return
  }
  const header = new Uint8Array(await selected.slice(0, 16).arrayBuffer())
  fileKind.value = new TextDecoder().decode(header) === 'SQLite format 3\0' ? 'sqlite' : 'sql'
  try {
    const response = await rqliteJSON<{ nodes: NodeInfo[] }>('/nodes?nonvoters&ver=2&timeout=2s')
    nodeCount.value = response.nodes?.length || 0
  } catch {
    nodeCount.value = 0
  }
}

function onInput(event: Event) {
  const input = event.target as HTMLInputElement
  void selectFile(input.files?.[0])
}

function onDrop(event: DragEvent) {
  void selectFile(event.dataTransfer?.files?.[0])
}

async function restore() {
  if (!file.value) return
  if (!window.confirm(`Restore ${file.value.name} via ${method.value.label}? This replaces all existing data.`)) return
  loading.value = true
  progress.value = 10
  error.value = ''
  message.value = ''
  try {
    const response = await rqliteRequest(method.value.endpoint, {
      method: 'POST',
      headers: { 'Content-Type': method.value.contentType },
      body: file.value,
    })
    const text = await response.text()
    let responseError = ''
    try {
      const data = JSON.parse(text) as { error?: string; results?: { error?: string }[] }
      responseError = data.error || data.results?.find((result) => result.error)?.error || ''
    } catch {
      // Successful /boot responses do not have to be JSON.
    }
    if (!response.ok || responseError) throw new Error(responseError || text || `HTTP ${response.status}`)
    recordRqliteOperation('restore', 'total')
    if (!nodeCount.value) recordRqliteOperation('restore', 'warnings')
    progress.value = 100
    message.value = `Restore completed successfully via ${method.value.label}.`
  } catch (err) {
    recordRqliteOperation('restore', 'errors')
    progress.value = 0
    error.value = err instanceof Error ? err.message : 'Restore failed.'
  } finally {
    loading.value = false
  }
}
</script>

<template>
  <div class="rqlite-page" data-testid="rqlite-restore-page">
    <header class="rqlite-header">
      <div>
        <div class="eyebrow">STORAGE / RQLITE</div>
        <h1>Restore</h1>
        <p>Replace the database from a SQLite binary or SQL text dump.</p>
      </div>
    </header>
    <v-alert
      type="warning"
      variant="tonal"
      title="Destructive operation"
      text="Restore replaces all existing data. Pause writes to the cluster before proceeding."
    />
    <v-card variant="outlined" class="form-panel"
      ><v-card-text>
        <label class="drop-zone" @dragover.prevent @drop.prevent="onDrop">
          <input type="file" accept=".db,.sqlite,.sqlite3,.sql,application/octet-stream,text/plain" @change="onInput" />
          <v-icon icon="mdi-cloud-upload-outline" size="42" />
          <strong>{{ file ? file.name : 'Choose or drop a restore file' }}</strong>
          <span v-if="file"
            >{{ fileKind === 'sqlite' ? 'SQLite binary' : 'SQL dump' }} / {{ formatBytes(file.size) }}</span
          >
          <span v-else>SQLite database or SQL dump</span>
        </label>
        <dl v-if="file" class="restore-meta">
          <dt>Method</dt>
          <dd>{{ method.label }}</dd>
          <dt>Cluster nodes</dt>
          <dd>{{ nodeCount || 'unknown' }}</dd>
        </dl>
        <v-progress-linear v-if="loading || progress" :model-value="progress" color="primary" height="8" rounded />
        <div class="form-actions">
          <v-btn
            color="error"
            prepend-icon="mdi-database-import-outline"
            :disabled="!file"
            :loading="loading"
            @click="restore"
            >Restore database</v-btn
          >
        </div>
      </v-card-text></v-card
    >
    <v-alert v-if="message" type="success" variant="tonal" :text="message" /><v-alert
      v-if="error"
      type="error"
      variant="tonal"
      title="Restore failed"
      :text="error"
    />
  </div>
</template>
