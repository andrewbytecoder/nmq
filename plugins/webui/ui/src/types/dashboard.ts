export type ResourceStats = {
  errors: number
  warnings: number
  total: number
}

export type EntryPointInfo = {
  name: string
  address: string
}

export type ProtocolOverview = {
  routers?: ResourceStats
  services?: ResourceStats
  middlewares?: ResourceStats
}

export type ApiOverview = {
  handlers?: ResourceStats
}

export type StorageOverview = {
  schema: ResourceStats
  query: ResourceStats
  backup: ResourceStats
  restore: ResourceStats
}

export type PlatformInstallComponentStatus = {
  component: string
  status: 'not_installed' | 'running' | 'succeeded' | 'failed'
  progress: number
  overallProgress: number
  detail: string
  sessionId?: string
  updatedAt: number
}

export type PlatformInstallStatus = {
  kubernetes: PlatformInstallComponentStatus
  harbor: PlatformInstallComponentStatus
}

export type DashboardOverview = {
  http?: ProtocolOverview
  tcp?: ProtocolOverview
  udp?: ProtocolOverview
  api?: ApiOverview
  features?: Record<string, boolean | string | number>
  providers?: string[]
}
