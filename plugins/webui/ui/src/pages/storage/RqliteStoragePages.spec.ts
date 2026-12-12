import { flushPromises, mount } from '@vue/test-utils'
import { afterEach, describe, expect, test, vi } from 'vitest'
import type { Component } from 'vue'
import { createMemoryHistory, createRouter } from 'vue-router'

import { vuetify } from '../../plugins/vuetify'

import RqliteHomePage from './RqliteHomePage.vue'
import RqliteQueryPage from './RqliteQueryPage.vue'
import RqliteSchemaPage from './RqliteSchemaPage.vue'

function response(data: unknown) {
  return { ok: true, status: 200, text: async () => JSON.stringify(data), json: async () => data } as Response
}

function testRouter() {
  return createRouter({
    history: createMemoryHistory(),
    routes: [
      { path: '/home', name: 'storage-rqlite-home', component: RqliteHomePage },
      { path: '/schema', name: 'storage-rqlite-schema', component: RqliteSchemaPage },
      { path: '/query', name: 'storage-rqlite-query', component: RqliteQueryPage },
    ],
  })
}

async function mountPage(component: Component, path = '/home') {
  const router = testRouter()
  await router.push(path)
  await router.isReady()
  return { router, wrapper: mount(component, { global: { plugins: [router, vuetify] } }) }
}

afterEach(() => {
  vi.unstubAllGlobals()
  localStorage.clear()
})

describe('rqlite storage pages', () => {
  test('renders cluster topology from the configured rqlite endpoint', async () => {
    vi.stubGlobal(
      'fetch',
      vi.fn(async (input: RequestInfo | URL) => {
        const path = input.toString()
        if (path === '/api/storage/rqlite') return response({ available: true, addresses: ['http://rqlite:4001'] })
        if (path.endsWith('/status'))
          return response({
            build: { version: '8.36.0' },
            node: { uptime: '1h2m' },
            os: { hostname: 'node-1' },
            runtime: { version: 'go1.24', GOOS: 'linux', GOARCH: 'amd64' },
            http: { bind_addr: '10.0.0.1:4001' },
            store: {
              node_id: '1',
              ready: true,
              raft: { state: 'Leader', voter: true },
              leader: { node_id: '1' },
              sqlite3: { version: '3.46', db_size_friendly: '2 MB' },
              snapshot_store: { snapshots: ['snap-1'] },
            },
          })
        return response({
          nodes: [
            {
              id: '1',
              api_addr: 'http://rqlite:4001',
              addr: 'rqlite:4002',
              leader: true,
              reachable: true,
              voter: true,
            },
            { id: '2', api_addr: 'http://replica:4001', addr: 'replica:4002', reachable: false, voter: false },
          ],
        })
      }),
    )

    const { wrapper } = await mountPage(RqliteHomePage)
    await flushPromises()
    expect(wrapper.text()).toContain('Cluster home')
    expect(wrapper.text()).toContain('http://rqlite:4001')
    expect(wrapper.text()).toContain('Leader')
    expect(wrapper.text()).toContain('1/2 reachable')
    expect(wrapper.text()).toContain('1 voter')
    expect(wrapper.text()).toContain('1 read replica')
    for (const section of ['SQLite', 'Store', 'Snapshots', 'OS / Runtime', 'HTTP', 'Raft']) {
      expect(wrapper.text()).toContain(section)
    }
    wrapper.unmount()
  })

  test('groups schema rows into tables', async () => {
    const fetchMock = vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
      if (input.toString() === '/api/storage/rqlite')
        return response({ available: true, addresses: ['http://rqlite:4001'] })
      if (typeof init?.body === 'string' && init.body.includes('COUNT(*)')) {
        return response({ results: [{ columns: ['COUNT(*)'], values: [[7]] }] })
      }
      return response({
        results: [
          {
            rows: [
              {
                table_name: 'users',
                table_sql: 'CREATE TABLE users',
                column_name: 'id',
                type: 'INTEGER',
                not_null: 1,
                pk: 1,
              },
            ],
          },
          { rows: [] },
        ],
      })
    })
    vi.stubGlobal('fetch', fetchMock)

    const { router, wrapper } = await mountPage(RqliteSchemaPage, '/schema')
    await flushPromises()
    expect(wrapper.text()).toContain('users')
    expect(wrapper.text()).toContain('1 columns')
    expect(wrapper.findAll('.v-expansion-panel--active')).toHaveLength(1)
    await wrapper.get('[aria-label="Collapse all tables"]').trigger('click')
    await flushPromises()
    expect(wrapper.findAll('.v-expansion-panel--active')).toHaveLength(0)
    await wrapper.get('[aria-label="Expand all tables"]').trigger('click')
    await flushPromises()
    expect(wrapper.findAll('.v-expansion-panel--active')).toHaveLength(1)
    expect(wrapper.text()).toContain('🔑')
    expect(wrapper.text()).not.toContain('Indexes & triggers')
    await wrapper.get('.schema-actions input[type="checkbox"]').setValue(true)
    await flushPromises()
    expect(localStorage.getItem('ncp_rqlite_schema_count_rows')).toBe('true')
    expect(wrapper.text()).toContain('7 rows')
    expect(
      fetchMock.mock.calls.some(([, init]) => typeof init?.body === 'string' && init.body.includes('COUNT(*)')),
    ).toBe(true)
    await wrapper.get('[aria-label="Preview first 100 rows from users"]').trigger('click')
    await flushPromises()
    expect(router.currentRoute.value.name).toBe('storage-rqlite-query')
    expect(router.currentRoute.value.query.sql).toBe('SELECT *\nFROM "users"\nLIMIT 100;')
    expect(router.currentRoute.value.query.run).toBe('1')
    wrapper.unmount()
  })

  test('executes SQL through the native request endpoint', async () => {
    const writeText = vi.fn(async () => undefined)
    vi.stubGlobal('navigator', { clipboard: { writeText } })
    const fetchMock = vi.fn(async (input: RequestInfo | URL) => {
      if (input.toString() === '/api/storage/rqlite')
        return response({ available: true, addresses: ['http://rqlite:4001'] })
      return response({
        results: [{ columns: ['answer', 'label', 'empty', 'nothing'], values: [[42, 'a,b', '', null]] }],
      })
    })
    vi.stubGlobal('fetch', fetchMock)

    const statement = 'SELECT *\nFROM "top_info"\nLIMIT 100;'
    const { wrapper } = await mountPage(RqliteQueryPage, `/query?sql=${encodeURIComponent(statement)}&run=1`)
    await flushPromises()
    expect(fetchMock.mock.calls.some(([input]) => input.toString().includes('/storage/rqlite/proxy/db/request?'))).toBe(
      true,
    )
    expect(wrapper.text()).toContain('42')
    expect(wrapper.text()).toContain('1 rows · 4 columns')
    expect(wrapper.find('.result-table-wrap').exists()).toBe(true)
    expect(wrapper.find('.result-table').exists()).toBe(true)
    expect(wrapper.text()).not.toContain('Horizontal scroll')
    await wrapper.get('[aria-label="Copy statement 1 result as CSV"]').trigger('click')
    await flushPromises()
    expect(writeText).toHaveBeenLastCalledWith('answer,label,empty,nothing\r\n42,"a,b","",NULL')
    await wrapper.get('[aria-label="Copy statement 1 result as JSON"]').trigger('click')
    await flushPromises()
    expect(writeText).toHaveBeenLastCalledWith(
      JSON.stringify([{ answer: 42, label: 'a,b', empty: '', nothing: null }], null, 2),
    )
    expect((wrapper.get('textarea').element as HTMLTextAreaElement).value).toBe(statement)
    wrapper.unmount()
  })
})
