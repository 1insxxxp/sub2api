// @vitest-environment node
import { describe, expect, it } from 'vitest'
import { collectPublicAdminReferences } from './publicLocaleKeys'

describe('public locale dependency scan', () => {
  it('follows shared and lazy components and includes conditional and dynamic keys', () => {
    const keys = collectPublicAdminReferences({
      '../../views/user/UsageView.vue': `<template>{{ t(billed ? 'usage.input' : 'admin.usage.inputTokens') }}</template>
        <script setup>import Header from '@/components/layout/AppHeader.vue'</script>`,
      '../../components/layout/AppHeader.vue': `<template>{{ t('admin.users.roles.' + role) }}</template>
        <script setup>const Help = () => import('../common/Help.vue')</script>`,
      '../../components/common/Help.vue': `<template>{{ t('admin.groups.rateLabel', { rate: format(1) }) }}</template>`,
      '../../views/admin/AccountsView.vue': `<template>{{ t('admin.accounts.title') }}</template>`,
    })
    expect(keys).toEqual(['admin.groups.rateLabel', 'admin.usage.inputTokens', 'admin.users.roles.'])
  })
})
