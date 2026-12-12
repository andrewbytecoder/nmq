import { mount } from '@vue/test-utils'
import { afterEach, describe, expect, test } from 'vitest'

import App from './App.vue'
import { vuetify } from './plugins/vuetify'
import { resolveRouterBase, router } from './router'

describe('App', () => {
  afterEach(() => {
    vi.unstubAllGlobals()
    localStorage.clear()
  })

  test('detects the dashboard base path from the current URL', () => {
    expect(resolveRouterBase('/dashboard/')).toBe('/dashboard/')
    expect(resolveRouterBase('/dashboard/http/routers')).toBe('/dashboard/')
    expect(resolveRouterBase('/proxy/dashboard/http/routers')).toBe('/proxy/dashboard/')
    expect(resolveRouterBase('/dashboard')).toBe('/dashboard/')
    expect(resolveRouterBase('/', '/custom/base')).toBe('/custom/base/')
  })

  test('renders the main dashboard shell', async () => {
    localStorage.setItem(
      'ncp_rqlite_query_history',
      JSON.stringify(['SELECT * FROM users;', 'UPDATE users SET active=1;']),
    )
    localStorage.setItem('ncp_rqlite_query_errors', '3')
    localStorage.setItem(
      'ncp_rqlite_operation_metrics',
      JSON.stringify({
        backup: { total: 4, warnings: 1, errors: 2 },
        restore: { total: 2, warnings: 1, errors: 1 },
      }),
    )

    vi.stubGlobal(
      'fetch',
      vi.fn(async (input: RequestInfo | URL) => {
        const path = typeof input === 'string' ? input : input.toString()

        if (path.endsWith('/api/entrypoints')) {
          return {
            ok: true,
            json: async () => [{ name: 'web', address: ':80' }],
          } as Response
        }

        if (path.endsWith('/api/overview')) {
          return {
            ok: true,
            json: async () => ({
              http: {
                routers: { total: 3, warnings: 0, errors: 0 },
                services: { total: 2, warnings: 0, errors: 0 },
                middlewares: { total: 1, warnings: 0, errors: 0 },
              },
              tcp: {
                routers: { total: 1, warnings: 0, errors: 0 },
                services: { total: 1, warnings: 0, errors: 0 },
                middlewares: { total: 0, warnings: 0, errors: 0 },
              },
              udp: {
                routers: { total: 1, warnings: 0, errors: 0 },
                services: { total: 1, warnings: 0, errors: 0 },
              },
              features: {
                metrics: true,
              },
              providers: ['docker'],
            }),
          } as Response
        }

        if (path.endsWith('/api/platform/install-status')) {
          return {
            ok: true,
            json: async () => ({
              kubernetes: {
                component: 'kubernetes',
                status: 'running',
                progress: 65,
                overallProgress: 15,
                detail: 'install control plane',
                updatedAt: 1_795_760_000_000,
              },
              harbor: {
                component: 'harbor',
                status: 'not_installed',
                progress: 0,
                overallProgress: 0,
                detail: 'topology is not configured',
                updatedAt: 0,
              },
            }),
          } as Response
        }

        if (path.endsWith('/api/storage/rqlite')) {
          return {
            ok: true,
            json: async () => ({ available: true, addresses: ['http://rqlite:4001'] }),
          } as Response
        }

        if (path.includes('/api/storage/rqlite/proxy/db/query')) {
          const payload = {
            results: [
              {
                rows: [
                  { table_name: 'users', pk: 1 },
                  { table_name: 'audit_log', pk: 0 },
                ],
              },
            ],
          }
          return {
            ok: true,
            text: async () => JSON.stringify(payload),
          } as Response
        }

        return {
          ok: false,
          status: 404,
          json: async () => ({}),
        } as Response
      }),
    )

    router.push('/')
    await router.isReady()

    const wrapper = mount(App, {
      global: {
        plugins: [router, vuetify],
      },
    })

    await new Promise((resolve) => setTimeout(resolve, 0))

    expect(wrapper.html()).toContain('NCP')
    expect(wrapper.html()).toContain('Dashboard')
    expect(wrapper.html()).toContain('Entrypoints')
    expect(wrapper.html()).toContain('docker')

    const platform = wrapper.get('[data-testid="platform-install-status"]')
    expect(platform.text()).toContain('Kubernetes')
    expect(platform.text()).toContain('running')
    expect(platform.text()).toContain('65%')
    expect(platform.text()).toContain('install control plane')
    expect(platform.text()).toContain('Harbor')
    expect(platform.text()).toContain('not installed')

    const storage = wrapper.get('[data-testid="storage-overview"]')
    const cards = storage.findAll('.stats-card')
    expect(cards).toHaveLength(4)
    expect(cards[0].text()).toContain('Schema')
    expect(cards[0].text()).toContain('Total2')
    expect(cards[0].text()).toContain('Warnings1')
    expect(cards[1].text()).toContain('Query')
    expect(cards[1].text()).toContain('Total2')
    expect(cards[1].text()).toContain('Warnings1')
    expect(cards[1].text()).toContain('Errors3')
    expect(cards[2].attributes('href')).toBe('/storage/rqlite/backup')
    expect(cards[2].text()).toContain('Total4')
    expect(cards[2].text()).toContain('Errors2')
    expect(cards[3].attributes('href')).toBe('/storage/rqlite/restore')
    expect(cards[3].text()).toContain('Total2')
    wrapper.unmount()
  })
})
