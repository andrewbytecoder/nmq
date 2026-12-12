export type NavItem = {
  path: string
  label: string
  icon: string
  description: string
}

export type NavSection = {
  key: string
  label?: string
  items: NavItem[]
}

export const navSections: NavSection[] = [
  {
    key: 'dashboard',
    items: [
      {
        path: '/',
        label: 'Dashboard',
        icon: 'mdi-view-dashboard-outline',
        description: 'Overview of entrypoints, protocol resources, providers, and enabled features.',
      },
    ],
  },
  {
    key: 'api',
    label: 'API',
    items: [
      {
        path: '/api/http-handlers',
        label: 'ROUTERS Handler',
        icon: 'mdi-api',
        description: 'Inspect request handlers exposed by the dpproxy gin service.',
      },
    ],
  },
  {
    key: 'http',
    label: 'HTTP',
    items: [
      {
        path: '/http/routers',
        label: 'HTTP Routers',
        icon: 'mdi-source-branch',
        description: 'Inspect HTTP routers and continue migrating list/detail pages from the legacy React UI.',
      },
      {
        path: '/http/services',
        label: 'HTTP Services',
        icon: 'mdi-server-network-outline',
        description: 'Inspect HTTP services, backend targets, and health information.',
      },
      {
        path: '/http/middlewares',
        label: 'HTTP Middlewares',
        icon: 'mdi-tune-variant',
        description: 'Inspect HTTP middlewares and their linked routers.',
      },
    ],
  },
  {
    key: 'tcp',
    label: 'TCP',
    items: [
      {
        path: '/tcp/routers',
        label: 'TCP Routers',
        icon: 'mdi-source-branch',
        description: 'Inspect TCP routers and their backend services.',
      },
      {
        path: '/tcp/services',
        label: 'TCP Services',
        icon: 'mdi-server-network-outline',
        description: 'Inspect TCP services, weighted targets, and protocol-specific settings.',
      },
      {
        path: '/tcp/middlewares',
        label: 'TCP Middlewares',
        icon: 'mdi-tune-variant',
        description: 'Inspect TCP middlewares and continue the Vue migration for detailed views.',
      },
    ],
  },
  {
    key: 'udp',
    label: 'UDP',
    items: [
      {
        path: '/udp/routers',
        label: 'UDP Routers',
        icon: 'mdi-source-branch',
        description: 'Inspect UDP routers and pending Vue rewrites for protocol resources.',
      },
      {
        path: '/udp/services',
        label: 'UDP Services',
        icon: 'mdi-server-network-outline',
        description: 'Inspect UDP services and datagram-oriented backend mappings.',
      },
    ],
  },
  {
    key: 'fileview',
    label: 'FileView',
    items: [
      {
        path: '/fileview',
        label: 'File Viewer',
        icon: 'mdi-file-eye-outline',
        description: 'Browse and edit files from the backend workdir with the embedded file manager.',
      },
    ],
  },
  {
    key: 'certificates',
    label: 'Certificates',
    items: [
      {
        path: '/certificates',
        label: 'Certificates',
        icon: 'mdi-certificate-outline',
        description: 'Inspect certificate inventory, expiry, and issuer metadata.',
      },
    ],
  },
  {
    key: 'storage',
    label: 'STORAGE',
    items: [
      {
        path: '/storage/rqlite/home',
        label: 'Home',
        icon: 'mdi-home-outline',
        description: 'Inspect rqlite cluster health and node topology.',
      },
      {
        path: '/storage/rqlite/schema',
        label: 'Schema',
        icon: 'mdi-database-outline',
        description: 'Inspect rqlite tables, columns, keys, and create statements.',
      },
      {
        path: '/storage/rqlite/query',
        label: 'Query',
        icon: 'mdi-code-tags',
        description: 'Run SQL directly against the configured rqlite cluster.',
      },
      {
        path: '/storage/rqlite/backup',
        label: 'Backup',
        icon: 'mdi-database-export-outline',
        description: 'Download a native SQLite or SQL backup from rqlite.',
      },
      {
        path: '/storage/rqlite/restore',
        label: 'Restore',
        icon: 'mdi-database-import-outline',
        description: 'Restore a SQLite database or SQL dump into rqlite.',
      },
    ],
  },
]

export const flatNavItems = navSections.flatMap((section) => section.items)
