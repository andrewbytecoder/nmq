<script setup lang="ts">
import { computed } from 'vue'

import { useDashboardOverview } from '../composables/useDashboardOverview'

const defaultResourceOrder = ['routers', 'services', 'middlewares'] as const

const providerIcons: Record<string, string> = {
  docker: 'mdi-docker',
  kubernetes: 'mdi-kubernetes',
  file: 'mdi-file-document-outline',
  internal: 'mdi-shield-outline',
  ecs: 'mdi-aws',
  consul: 'mdi-database-outline',
  redis: 'mdi-database',
  nomad: 'mdi-hexagon-multiple-outline',
}

const {
  loading,
  error,
  entrypoints,
  overview,
  storageOverview,
  platformStatus,
  platformStatusError,
  features,
  resourceGroups,
  reload,
} = useDashboardOverview()

const providerList = computed(() => overview.value?.providers ?? [])
const apiHandlersStats = computed(() => overview.value?.api?.handlers)
const storageCards = computed(() => [
  {
    key: 'schema' as const,
    title: 'Schema',
    route: '/storage/rqlite/schema',
    icon: 'mdi-table-multiple',
    description: 'Tables / without primary key / request errors',
    stats: storageOverview.value?.schema,
  },
  {
    key: 'query' as const,
    title: 'Query',
    route: '/storage/rqlite/query',
    icon: 'mdi-code-tags',
    description: 'History / write commands / failed runs',
    stats: storageOverview.value?.query,
  },
  {
    key: 'backup' as const,
    title: 'Backup',
    route: '/storage/rqlite/backup',
    icon: 'mdi-database-export-outline',
    description: 'Successful / direct-node / failed backups',
    stats: storageOverview.value?.backup,
  },
  {
    key: 'restore' as const,
    title: 'Restore',
    route: '/storage/rqlite/restore',
    icon: 'mdi-database-import-outline',
    description: 'Successful / topology-unknown / failed restores',
    stats: storageOverview.value?.restore,
  },
])
const platformCards = computed(() => [
  {
    key: 'kubernetes' as const,
    title: 'Kubernetes',
    icon: 'mdi-kubernetes',
    value: platformStatus.value?.kubernetes,
  },
  {
    key: 'harbor' as const,
    title: 'Harbor',
    icon: 'mdi-database-sync-outline',
    value: platformStatus.value?.harbor,
  },
])

function installStatusColor(status?: string) {
  if (status === 'succeeded') return 'success'
  if (status === 'failed') return 'error'
  if (status === 'running') return 'primary'
  return 'secondary'
}

function installStatusLabel(status?: string) {
  return (status || 'unknown').replace('_', ' ')
}

function formatUpdatedAt(value?: number) {
  return value ? new Date(value).toLocaleString() : '-'
}

function titleCase(value: string) {
  return value.charAt(0).toUpperCase() + value.slice(1)
}

function providerIcon(name: string) {
  return providerIcons[name.toLowerCase()] ?? 'mdi-cloud-outline'
}
</script>

<template>
  <div class="dashboard-shell">
    <section class="hero-strip">
      <div>
        <div class="eyebrow">Overview</div>
        <h1 class="hero-title">NCP dashboard.</h1>
        <p class="hero-copy">
          NCP (Not only Cloud Platform) is a unified operations platform providing product deployment, topology
          management, log monitoring, and resource scheduling capabilities to help teams manage the full lifecycle of
          distributed systems efficiently.
        </p>
      </div>
      <div class="hero-actions">
        <v-btn color="primary" prepend-icon="mdi-refresh" @click="reload">Refresh</v-btn>
        <v-chip color="secondary" variant="tonal">Static build path preserved</v-chip>
      </div>
    </section>

    <v-alert
      v-if="error"
      type="warning"
      variant="tonal"
      border="start"
      title="Dashboard data is unavailable"
      :text="error"
    />

    <template v-if="loading">
      <v-row dense>
        <v-col v-for="index in 4" :key="`skeleton-entry-${index}`" cols="12" md="3">
          <v-skeleton-loader type="article" />
        </v-col>
      </v-row>
      <v-row dense class="mt-2">
        <v-col v-for="index in 6" :key="`skeleton-card-${index}`" cols="12" md="4">
          <v-skeleton-loader type="card" />
        </v-col>
      </v-row>
    </template>

    <template v-else>
      <section class="dashboard-section">
        <div class="section-heading">
          <h2>Entrypoints</h2>
          <span>{{ entrypoints.length }} configured</span>
        </div>
        <v-row dense>
          <v-col v-for="entrypoint in entrypoints" :key="entrypoint.name" cols="12" md="4" lg="3">
            <v-card rounded="xl" variant="elevated" class="fill-height">
              <v-card-item>
                <v-card-title>{{ entrypoint.name }}</v-card-title>
                <v-card-subtitle>{{ entrypoint.address }}</v-card-subtitle>
              </v-card-item>
            </v-card>
          </v-col>
          <v-col v-if="!entrypoints.length" cols="12">
            <v-alert type="info" variant="tonal" text="No entrypoints are currently exposed by the API." />
          </v-col>
        </v-row>
      </section>

      <section class="dashboard-section" data-testid="platform-install-status">
        <div class="section-heading">
          <h2>Platform Installation</h2>
          <span>Installer callbacks</span>
        </div>
        <v-alert
          v-if="platformStatusError"
          type="warning"
          variant="tonal"
          title="Installation status is unavailable"
          :text="platformStatusError"
        />
        <v-row dense>
          <v-col v-for="card in platformCards" :key="card.key" cols="12" md="6">
            <v-card rounded="xl" variant="elevated" class="install-status-card fill-height">
              <v-card-item>
                <template #prepend>
                  <v-avatar :color="installStatusColor(card.value?.status)" variant="tonal">
                    <v-icon :icon="card.icon" />
                  </v-avatar>
                </template>
                <v-card-title>{{ card.title }}</v-card-title>
                <template #append>
                  <v-chip :color="installStatusColor(card.value?.status)" size="small" variant="tonal">
                    {{ installStatusLabel(card.value?.status) }}
                  </v-chip>
                </template>
              </v-card-item>
              <v-card-text class="install-status-content">
                <div class="install-progress-heading">
                  <span>Component progress</span>
                  <strong>{{ card.value?.progress ?? 0 }}%</strong>
                </div>
                <v-progress-linear
                  :model-value="card.value?.progress ?? 0"
                  :color="installStatusColor(card.value?.status)"
                  height="10"
                  rounded
                  striped
                />
                <div class="install-meta-grid">
                  <div><span>Overall deployment</span><strong>{{ card.value?.overallProgress ?? 0 }}%</strong></div>
                  <div><span>Last update</span><strong>{{ formatUpdatedAt(card.value?.updatedAt) }}</strong></div>
                </div>
                <div class="install-detail">{{ card.value?.detail || 'No installer status reported.' }}</div>
              </v-card-text>
            </v-card>
          </v-col>
        </v-row>
      </section>

      <section v-for="group in resourceGroups" :key="group.key" class="dashboard-section">
        <div class="section-heading">
          <h2>{{ group.title }}</h2>
          <span>{{ group.routePrefix }}</span>
        </div>
        <v-row dense>
          <template v-if="group.hasData">
            <v-col
              v-for="resourceKey in group.key === 'udp' ? ['routers', 'services'] : defaultResourceOrder"
              :key="`${group.key}-${resourceKey}`"
              cols="12"
              md="4"
            >
              <v-card :to="`${group.routePrefix}/${resourceKey}`" rounded="xl" variant="elevated" class="stats-card">
                <v-card-item>
                  <template #prepend>
                    <v-avatar color="primary" variant="tonal">
                      <v-icon icon="mdi-chart-box-outline" />
                    </v-avatar>
                  </template>
                  <v-card-title>{{ titleCase(resourceKey) }}</v-card-title>
                  <v-card-subtitle>Open {{ group.title }} {{ resourceKey }} page</v-card-subtitle>
                </v-card-item>
                <v-card-text>
                  <div class="stats-grid">
                    <div class="stat-pill">
                      <span class="stat-label">Total</span>
                      <strong>{{ group.stats[resourceKey]?.total ?? 0 }}</strong>
                    </div>
                    <div class="stat-pill warning">
                      <span class="stat-label">Warnings</span>
                      <strong>{{ group.stats[resourceKey]?.warnings ?? 0 }}</strong>
                    </div>
                    <div class="stat-pill danger">
                      <span class="stat-label">Errors</span>
                      <strong>{{ group.stats[resourceKey]?.errors ?? 0 }}</strong>
                    </div>
                  </div>
                </v-card-text>
              </v-card>
            </v-col>
          </template>
          <v-col v-else cols="12">
            <v-alert type="info" variant="tonal" text="No related objects to show." />
          </v-col>
        </v-row>
      </section>

      <section class="dashboard-section" data-testid="storage-overview">
        <div class="section-heading">
          <h2>STORAGE</h2>
          <span>/storage/rqlite</span>
        </div>
        <v-row dense>
          <v-col v-for="card in storageCards" :key="card.key" cols="12" md="6" xl="3">
            <v-card :to="card.route" rounded="xl" variant="elevated" class="stats-card fill-height">
              <v-card-item>
                <template #prepend>
                  <v-avatar color="primary" variant="tonal">
                    <v-icon :icon="card.icon" />
                  </v-avatar>
                </template>
                <v-card-title>{{ card.title }}</v-card-title>
                <v-card-subtitle>{{ card.description }}</v-card-subtitle>
              </v-card-item>
              <v-card-text>
                <div class="stats-grid">
                  <div class="stat-pill">
                    <span class="stat-label">Total</span>
                    <strong>{{ card.stats?.total ?? 0 }}</strong>
                  </div>
                  <div class="stat-pill warning">
                    <span class="stat-label">Warnings</span>
                    <strong>{{ card.stats?.warnings ?? 0 }}</strong>
                  </div>
                  <div class="stat-pill danger">
                    <span class="stat-label">Errors</span>
                    <strong>{{ card.stats?.errors ?? 0 }}</strong>
                  </div>
                </div>
              </v-card-text>
            </v-card>
          </v-col>
        </v-row>
      </section>

      <section class="dashboard-section">
        <div class="section-heading">
          <h2>API</h2>
          <span>/api/http-handlers</span>
        </div>
        <v-row dense>
          <template v-if="apiHandlersStats">
            <v-col cols="12" md="4">
              <v-card to="/api/http-handlers" rounded="xl" variant="elevated" class="stats-card">
                <v-card-item>
                  <template #prepend>
                    <v-avatar color="primary" variant="tonal">
                      <v-icon icon="mdi-api" />
                    </v-avatar>
                  </template>
                  <v-card-title>ROUTERS Handler</v-card-title>
                  <v-card-subtitle>Open API handler catalog</v-card-subtitle>
                </v-card-item>
                <v-card-text>
                  <div class="stats-grid">
                    <div class="stat-pill">
                      <span class="stat-label">Total</span>
                      <strong>{{ apiHandlersStats.total ?? 0 }}</strong>
                    </div>
                    <div class="stat-pill warning">
                      <span class="stat-label">Warnings</span>
                      <strong>{{ apiHandlersStats.warnings ?? 0 }}</strong>
                    </div>
                    <div class="stat-pill danger">
                      <span class="stat-label">Errors</span>
                      <strong>{{ apiHandlersStats.errors ?? 0 }}</strong>
                    </div>
                  </div>
                </v-card-text>
              </v-card>
            </v-col>
          </template>
          <v-col v-else cols="12">
            <v-alert type="info" variant="tonal" text="No related objects to show." />
          </v-col>
        </v-row>
      </section>

      <section class="dashboard-section">
        <div class="section-heading">
          <h2>Features</h2>
          <span>{{ features.length }} detected</span>
        </div>
        <v-row dense>
          <v-col v-for="feature in features" :key="feature.name" cols="12" md="4" lg="3">
            <v-card rounded="xl" variant="outlined" class="fill-height">
              <v-card-item>
                <template #prepend>
                  <v-avatar color="success" variant="tonal">
                    <v-icon icon="mdi-star-four-points-outline" />
                  </v-avatar>
                </template>
                <v-card-title>{{ titleCase(feature.name) }}</v-card-title>
                <v-card-subtitle>{{ String(feature.value) }}</v-card-subtitle>
              </v-card-item>
            </v-card>
          </v-col>
          <v-col v-if="!features.length" cols="12">
            <v-alert type="info" variant="tonal" text="No related objects to show." />
          </v-col>
        </v-row>
      </section>

      <section class="dashboard-section">
        <div class="section-heading">
          <h2>Providers</h2>
          <span>{{ providerList.length }} active</span>
        </div>
        <v-row dense>
          <v-col v-for="provider in providerList" :key="provider" cols="12" md="4" lg="3">
            <v-card rounded="xl" variant="elevated" class="fill-height provider-card">
              <v-icon :icon="providerIcon(provider)" size="40" color="primary" />
              <div class="provider-name">{{ provider }}</div>
            </v-card>
          </v-col>
          <v-col v-if="!providerList.length" cols="12">
            <v-alert type="info" variant="tonal" text="No related objects to show." />
          </v-col>
        </v-row>
      </section>
    </template>
  </div>
</template>

<style scoped>
.dashboard-shell {
  display: grid;
  gap: 1.5rem;
}

.hero-strip {
  display: flex;
  gap: 1.5rem;
  justify-content: space-between;
  padding: 1.5rem;
  border-radius: 1.5rem;
  background:
    radial-gradient(circle at top right, rgba(123, 211, 137, 0.25), transparent 26%),
    linear-gradient(135deg, rgba(31, 138, 168, 0.14) 0%, rgba(84, 180, 214, 0.08) 100%);
}

.eyebrow {
  margin-bottom: 0.6rem;
  color: rgb(var(--v-theme-primary));
  font-size: 0.8rem;
  font-weight: 700;
  letter-spacing: 0.08em;
  text-transform: uppercase;
}

.hero-title {
  margin: 0;
  max-width: 48rem;
  color: rgb(var(--v-theme-on-background));
  font-size: clamp(2rem, 4vw, 3.2rem);
  line-height: 1.05;
}

.hero-copy {
  max-width: 52rem;
  margin: 1rem 0 0;
  color: rgba(var(--v-theme-on-background), 0.7);
  line-height: 1.75;
}

.hero-actions {
  display: flex;
  gap: 0.75rem;
  align-items: flex-start;
  flex-wrap: wrap;
}

.dashboard-section {
  display: grid;
  gap: 1rem;
}

.section-heading {
  display: flex;
  justify-content: space-between;
  gap: 1rem;
  align-items: baseline;
}

.section-heading h2 {
  margin: 0;
  color: rgb(var(--v-theme-on-background));
  font-size: 1.4rem;
}

.section-heading span {
  color: rgba(var(--v-theme-on-background), 0.62);
  font-size: 0.95rem;
}

.stats-card {
  cursor: pointer;
}

.install-status-content {
  display: grid;
  gap: 0.9rem;
}

.install-progress-heading,
.install-meta-grid > div {
  display: flex;
  justify-content: space-between;
  gap: 1rem;
}

.install-progress-heading span,
.install-meta-grid span {
  color: rgba(var(--v-theme-on-surface), 0.65);
  font-size: 0.78rem;
  text-transform: uppercase;
}

.install-meta-grid {
  display: grid;
  gap: 0.5rem;
  grid-template-columns: repeat(2, minmax(0, 1fr));
}

.install-detail {
  min-height: 2.5rem;
  padding: 0.75rem;
  border-radius: 0.5rem;
  background: rgba(var(--v-theme-primary), 0.08);
  color: rgba(var(--v-theme-on-surface), 0.78);
  overflow-wrap: anywhere;
}

.stats-grid {
  display: grid;
  gap: 0.75rem;
  grid-template-columns: repeat(3, minmax(0, 1fr));
}

.stat-pill {
  display: grid;
  gap: 0.2rem;
  padding: 0.9rem;
  border-radius: 1rem;
  background: rgba(var(--v-theme-primary), 0.12);
}

.stat-pill.warning {
  background: rgba(var(--v-theme-warning), 0.14);
}

.stat-pill.danger {
  background: rgba(var(--v-theme-error), 0.13);
}

.stat-label {
  color: rgba(var(--v-theme-on-surface), 0.68);
  font-size: 0.78rem;
  text-transform: uppercase;
  letter-spacing: 0.05em;
}

.provider-card {
  display: grid;
  place-items: center;
  gap: 0.85rem;
  min-height: 11rem;
  text-transform: capitalize;
}

.provider-name {
  color: rgb(var(--v-theme-on-surface));
  font-size: 1rem;
  font-weight: 600;
}

@media (max-width: 960px) {
  .hero-strip {
    flex-direction: column;
  }

  .stats-grid {
    grid-template-columns: 1fr;
  }

  .install-meta-grid {
    grid-template-columns: 1fr;
  }
}
</style>
