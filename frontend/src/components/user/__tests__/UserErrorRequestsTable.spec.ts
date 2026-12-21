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

it('passes the selected appearance through to both IP lookup controls', () => {
  const wrapper = mount(UserErrorRequestsTable, {
    props: {
      rows: [{ id: 1, client_ip: '192.0.2.1' } as UserErrorRequest],
      total: 1, page: 1, pageSize: 20, loading: false, passion: true,
    },
    global: { stubs: {
      IpGeoCell: true, IpGeoBatchToolbar: true, Pagination: true, UserErrorDetailModal: true,
      DataTable: { props: ['data'], template: '<div><div v-for="row in data" :key="row.id"><slot name="cell-client_ip" :row="row" /></div></div>' },
    } },
  })
  expect(wrapper.getComponent(IpGeoCell).props('passion')).toBe(true)
  expect(wrapper.getComponent(IpGeoBatchToolbar).props('passion')).toBe(true)
  wrapper.unmount()
})
