import { expect, it, vi } from 'vitest'
import { mount } from '@vue/test-utils'
import UserErrorRequestsTable from '../UserErrorRequestsTable.vue'
import IpGeoCell from '@/components/common/IpGeoCell.vue'
import IpGeoBatchToolbar from '@/components/common/IpGeoBatchToolbar.vue'
import type { UserErrorRequest } from '@/types'

vi.mock('vue-i18n', async (importOriginal) => ({
  ...await importOriginal<typeof import('vue-i18n')>(),
  useI18n: () => ({ t: (key: string) => key }),
}))

it('shows an interrupted HTTP 200 separately from a successful stream', () => {
  const wrapper = mount(UserErrorRequestsTable, {
    props: {
      rows: [{ id: 1, status_code: 200, client_canceled: true, category: 'client_cancel' } as UserErrorRequest],
      total: 1, page: 1, pageSize: 20, loading: false,
    },
    global: { stubs: {
      IpGeoBatchToolbar: true,
      Pagination: true,
      UserErrorDetailModal: true,
      DataTable: { props: ['data'], template: '<div><div v-for="row in data" :key="row.id"><slot name="cell-status" :row="row" /><slot name="cell-category" :row="row" /></div></div>' },
    } },
  })
  expect(wrapper.text()).toContain('200')
  expect(wrapper.get('[data-testid="error-client-canceled"]').attributes('title')).toBe('usage.errors.clientCanceledHint')
  expect(wrapper.text()).toContain('usage.errors.categories.client_cancel')
  wrapper.unmount()
})

it('keeps only per-IP lookup and distinguishes the request mode on errors', () => {
  const wrapper = mount(UserErrorRequestsTable, {
    props: {
      rows: [
        { id: 1, client_ip: '192.0.2.1', request_type: 1 },
        { id: 2, stream: true },
        { id: 3 },
      ] as UserErrorRequest[],
      total: 3, page: 1, pageSize: 20, loading: false, passion: true,
    },
    global: { stubs: {
      IpGeoCell: true, IpGeoBatchToolbar: true, Pagination: true, UserErrorDetailModal: true,
      DataTable: { props: ['data'], template: '<div><div v-for="row in data" :key="row.id"><slot name="cell-client_ip" :row="row" /><slot name="cell-type" :row="row" /></div></div>' },
    } },
  })
  expect(wrapper.getComponent(IpGeoCell).props('passion')).toBe(true)
  expect(wrapper.findComponent(IpGeoBatchToolbar).exists()).toBe(false)
  expect(wrapper.findAll('[data-testid="request-type-badge"]').map(badge => badge.text())).toEqual(['usage.sync', 'usage.stream'])
  wrapper.unmount()
})
