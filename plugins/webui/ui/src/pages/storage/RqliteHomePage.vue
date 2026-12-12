<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'

import { getRqliteConnection, rqliteJSON } from '../../lib/rqlite'

type NodeInfo = {
  id: string | number
  api_addr?: string
  addr?: string
  reachable?: boolean
  leader?: boolean
  voter?: boolean
  time?: number
}

type RqliteStatus = {
  store?: Record<string, unknown>
  [key: string]: unknown
}

type DetailSection = {
  title: string
  rows: Array<{ label: string; value: unknown }>
}

const loading = ref(false)
const error = ref('')
const autoRefresh = ref(true)
const status = ref<RqliteStatus>({})
const nodes = ref<NodeInfo[]>([])
const address = ref('')
const updatedAt = ref<Date | null>(null)
let timer: ReturnType<typeof setInterval> | undefined

const store = computed(() => asRecord(status.value.store))
const raft = computed(() => asRecord(store.value.raft))
const sqlite = computed(() => asRecord(store.value.sqlite3))
const leaderId = computed(() => String(asRecord(store.value.leader).node_id ?? ''))
const reachableCount = computed(() => nodes.value.filter((node) => node.reachable === true).length)
const voterCount = computed(() => nodes.value.filter((node) => node.voter !== false).length)
const replicaCount = computed(() => nodes.value.length - voterCount.value)
const allReachable = computed(() => nodes.value.length > 0 && reachableCount.value === nodes.value.length)
const localNode = computed(() => nodes.value.find((node) => String(node.id) === String(store.value.node_id ?? '')))

const nodeStats = computed(() => [
  { label: 'Version', value: getValue(status.value, 'build', 'version') },
  { label: 'Uptime', value: getValue(status.value, 'node', 'uptime') },
  { label: 'DB size', value: sqlite.value.db_size_friendly },
  { label: 'Ready', value: store.value.ready },
])

const detailSections = computed<DetailSection[]>(() => {
  const connectionStats = asRecord(sqlite.value.conn_pool_stats)
  const readOnlyConnections = asRecord(connectionStats.ro)
  const readWriteConnections = asRecord(connectionStats.rw)
  const memoryStats = asRecord(sqlite.value.mem_stats)
  const snapshotStore = asRecord(store.value.snapshot_store)
  const snapshots = Array.isArray(snapshotStore.snapshots) ? snapshotStore.snapshots : undefined

  return [
    {
      title: 'SQLite',
      rows: [
        row('Version', sqlite.value.version),
        row('DB Size', sqlite.value.db_size_friendly),
        row('WAL Size', sqlite.value.wal_size),
        row('Path', sqlite.value.path),
        row('Last Modified', sqlite.value.last_modified),
        row('Page Size', memoryStats.page_size),
        row('Page Count', memoryStats.page_count),
        row('RW Connections (in-use / idle)', connectionLabel(readWriteConnections)),
        row('RO Connections (in-use / idle)', connectionLabel(readOnlyConnections)),
        row('Extensions', arrayLabel(sqlite.value.extensions)),
      ],
    },
    {
      title: 'Store',
      rows: [
        row('FSM Index', store.value.fsm_index),
        row('FSM Term', store.value.fsm_term),
        row('DB Applied Index', store.value.db_applied_index),
        row('Ready', store.value.ready),
        row('Apply Timeout', store.value.apply_timeout),
        row('Election Timeout', store.value.election_timeout),
        row('Heartbeat Timeout', store.value.heartbeat_timeout),
        row('Snapshot Threshold', store.value.snapshot_threshold),
        row('Snapshot Interval', store.value.snapshot_interval),
        row('Trailing Logs', store.value.trailing_logs),
        row('Data Directory', store.value.dir),
        row('Directory Size', store.value.dir_size_friendly),
      ],
    },
    {
      title: 'Snapshots',
      rows: [
        row('Interval', store.value.snapshot_interval),
        row('Threshold', store.value.snapshot_threshold),
        row('Count', snapshots?.length),
        row('Snapshots', snapshots ? (snapshots.length ? snapshots.join(', ') : 'None') : undefined),
      ],
    },
    {
      title: 'OS / Runtime',
      rows: [
        row('Hostname', getValue(status.value, 'os', 'hostname')),
        row('PID', getValue(status.value, 'os', 'pid')),
        row('Executable', getValue(status.value, 'os', 'executable')),
        row('Go Version', getValue(status.value, 'runtime', 'version')),
        row('GOOS / GOARCH', runtimePlatform()),
        row('GOMAXPROCS', getValue(status.value, 'runtime', 'GOMAXPROCS')),
        row('Num CPU', getValue(status.value, 'runtime', 'num_cpu')),
        row('Goroutines', getValue(status.value, 'runtime', 'num_goroutine')),
      ],
    },
    {
      title: 'HTTP',
      rows: [
        row('Bind Address', getValue(status.value, 'http', 'bind_addr')),
        row('Auth', getValue(status.value, 'http', 'auth')),
        row('TLS', getValue(status.value, 'http', 'tls', 'enabled')),
      ],
    },
    {
      title: 'Raft',
      rows: [
        row('State', raft.value.state),
        row('Term', raft.value.term),
        row('Commit Index', raft.value.commit_index),
        row('Applied Index', raft.value.applied_index),
        row('Last Log Index', raft.value.last_log_index),
        row('Last Log Term', raft.value.last_log_term),
        row('Last Snapshot Index', raft.value.last_snapshot_index),
        row('Last Snapshot Term', raft.value.last_snapshot_term),
        row('Last Contact', raft.value.last_contact),
        row('Num Peers', raft.value.num_peers),
        row('Protocol Version', raft.value.protocol_version),
        row('Voter', raft.value.voter),
        row('Log Size', raft.value.log_size_friendly),
      ],
    },
  ]
})

function asRecord(value: unknown): Record<string, unknown> {
  return value && typeof value === 'object' && !Array.isArray(value) ? (value as Record<string, unknown>) : {}
}

function getValue(value: unknown, ...path: string[]): unknown {
  return path.reduce<unknown>((current, key) => asRecord(current)[key], value)
}

function row(label: string, value: unknown) {
  return { label, value }
}

function displayValue(value: unknown) {
  if (value === undefined || value === null || value === '') return 'N/A'
  if (typeof value === 'boolean') return value ? 'Yes' : 'No'
  return String(value)
}

function connectionLabel(value: Record<string, unknown>) {
  return value.in_use === undefined ? undefined : `${value.in_use} / ${value.idle ?? 0}`
}

function arrayLabel(value: unknown) {
  return Array.isArray(value) ? (value.length ? value.join(', ') : 'None') : undefined
}

function runtimePlatform() {
  const goos = getValue(status.value, 'runtime', 'GOOS')
  const goarch = getValue(status.value, 'runtime', 'GOARCH')
  return goos === undefined ? undefined : `${goos} / ${goarch ?? 'N/A'}`
}

function nodeRole(node: NodeInfo) {
  if (node.leader || String(node.id) === leaderId.value) return 'Leader'
  return node.voter === false ? 'Read replica' : 'Follower'
}

async function load() {
  if (loading.value) return
  loading.value = true
  error.value = ''
  try {
    const connection = await getRqliteConnection()
    address.value = connection.addresses[0]
    const [statusResponse, nodesResponse] = await Promise.all([
      rqliteJSON<RqliteStatus>('/status'),
      rqliteJSON<{ nodes: NodeInfo[] }>('/nodes?nonvoters&ver=2&timeout=2s'),
    ])
    status.value = statusResponse
    nodes.value = nodesResponse.nodes || []
    updatedAt.value = new Date()
  } catch (err) {
    error.value = err instanceof Error ? err.message : 'Unable to load rqlite cluster status.'
  } finally {
    loading.value = false
  }
}

function syncTimer(enabled: boolean) {
  if (timer) clearInterval(timer)
  timer = enabled ? setInterval(load, 5000) : undefined
}

watch(autoRefresh, syncTimer)
onMounted(() => {
  void load()
  syncTimer(autoRefresh.value)
})
onBeforeUnmount(() => timer && clearInterval(timer))
</script>

<template>
  <div class="rqlite-page" data-testid="rqlite-home-page">
    <header class="rqlite-header">
      <div>
        <div class="eyebrow">STORAGE / RQLITE</div>
        <h1>Cluster home</h1>
        <p>Live health and topology reported by the configured rqlite service.</p>
      </div>
      <div class="header-actions">
        <v-switch v-model="autoRefresh" color="primary" label="Auto-refresh" hide-details density="compact" />
        <v-btn icon="mdi-refresh" variant="outlined" :loading="loading" title="Refresh cluster" @click="load" />
      </div>
    </header>

    <v-alert v-if="error" type="warning" variant="tonal" title="rqlite is unavailable" :text="error" />

    <section class="cluster-summary" aria-label="Cluster summary">
      <span :class="['cluster-health', allReachable ? 'is-reachable' : 'is-unreachable']">
        <i class="cluster-dot" />{{ reachableCount }}/{{ nodes.length }} reachable
      </span>
      <span
        >Leader <strong>{{ leaderId || 'unknown' }}</strong></span
      >
      <span>{{ voterCount }} voter{{ voterCount === 1 ? '' : 's' }}</span>
      <span v-if="replicaCount">{{ replicaCount }} read replica{{ replicaCount === 1 ? '' : 's' }}</span>
      <span class="cluster-observed">Observed {{ updatedAt?.toLocaleTimeString() || '-' }}</span>
    </section>

    <div class="cluster-workspace">
      <aside class="node-inspector">
        <div class="inspector-heading">
          <span>This node</span>
          <h2>Node {{ store.node_id || 'unknown' }}</h2>
          <div class="inspector-state">
            <strong>{{ raft.state || 'Unknown' }}</strong>
            <span>{{ localNode?.voter === false ? 'Read replica' : 'Voter' }}</span>
          </div>
        </div>
        <dl class="inspector-meta">
          <dt>API address</dt>
          <dd>{{ localNode?.api_addr || address || 'N/A' }}</dd>
          <dt>Raft address</dt>
          <dd>{{ localNode?.addr || 'N/A' }}</dd>
        </dl>
        <dl class="inspector-stats">
          <div v-for="item in nodeStats" :key="item.label">
            <dt>{{ item.label }}</dt>
            <dd>{{ displayValue(item.value) }}</dd>
          </div>
        </dl>
        <v-expansion-panels class="status-sections" multiple variant="accordion">
          <v-expansion-panel v-for="section in detailSections" :key="section.title">
            <v-expansion-panel-title>{{ section.title }}</v-expansion-panel-title>
            <v-expansion-panel-text>
              <dl class="status-detail-list">
                <template v-for="item in section.rows" :key="item.label"
                  ><dt>{{ item.label }}</dt>
                  <dd>{{ displayValue(item.value) }}</dd></template
                >
              </dl>
            </v-expansion-panel-text>
          </v-expansion-panel>
        </v-expansion-panels>
      </aside>

      <section class="topology-panel">
        <div class="section-heading">
          <h2>Topology</h2>
          <span>{{ nodes.length }} nodes</span>
        </div>
        <div class="node-grid">
          <v-card
            v-for="node in nodes"
            :key="node.id"
            variant="outlined"
            :class="[
              'node-card',
              {
                'is-leader': nodeRole(node) === 'Leader',
                'is-replica': node.voter === false,
                'is-unreachable': node.reachable === false,
              },
            ]"
          >
            <v-card-text>
              <div class="node-title-row">
                <div>
                  <span class="node-kicker"
                    >{{ nodeRole(node) === 'Leader' ? '★' : node.voter === false ? '◇' : '●' }} Node</span
                  >
                  <h3>{{ node.id }} <small v-if="String(node.id) === String(store.node_id)">This node</small></h3>
                </div>
                <v-chip :color="nodeRole(node) === 'Leader' ? 'primary' : 'secondary'" size="small" variant="tonal">
                  {{ nodeRole(node) }}
                </v-chip>
              </div>
              <dl class="detail-list">
                <dt>API</dt>
                <dd>{{ node.api_addr || '-' }}</dd>
                <dt>Raft</dt>
                <dd>{{ node.addr || '-' }}</dd>
                <dt>Health</dt>
                <dd :class="['reachability', node.reachable === false ? 'is-unreachable' : 'is-reachable']">
                  <i class="cluster-dot" />{{ node.reachable === false ? 'Unreachable' : 'Reachable' }}
                </dd>
                <dt>Probe</dt>
                <dd>{{ typeof node.time === 'number' ? `${(node.time * 1000).toFixed(1)} ms` : '-' }}</dd>
              </dl>
            </v-card-text>
          </v-card>
          <template v-if="loading && !nodes.length">
            <v-skeleton-loader v-for="index in 3" :key="index" type="card" />
          </template>
        </div>
        <p class="cluster-perspective">
          Observed from node {{ store.node_id || 'unknown' }}. Reachability does not measure replication health.
        </p>
      </section>
    </div>

    <v-expansion-panels v-if="Object.keys(status).length" variant="accordion">
      <v-expansion-panel title="Raw status JSON">
        <v-expansion-panel-text>
          <pre class="json-view">{{ JSON.stringify(status, null, 2) }}</pre>
        </v-expansion-panel-text>
      </v-expansion-panel>
    </v-expansion-panels>
  </div>
</template>
