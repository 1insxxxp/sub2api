import { describe, expect, it } from 'vitest'
import { mount } from '@vue/test-utils'
import { createI18n } from 'vue-i18n'
import type { RiskEvidenceRule, RiskReviewEvidence } from '@/api/riskEvidence'
import checkinRisk from '@/i18n/locales/zh/admin/checkinRisk'
import checkinRiskEn from '@/i18n/locales/en/admin/checkinRisk'
import onsiteSupport from '@/i18n/locales/zh/onsiteSupport'
import onsiteSupportEn from '@/i18n/locales/en/onsiteSupport'
import RiskEvidenceDetails from '../RiskEvidenceDetails.vue'

const snapshot = (rules: RiskEvidenceRule[]): RiskReviewEvidence => ({
  version: 1,
  captured_at: '2026-12-04T01:00:00Z',
  rules,
})

function render(
  evidence?: RiskReviewEvidence | null,
  options: { locale?: 'zh' | 'en'; fallbackRules?: RiskEvidenceRule[]; context?: 'checkin' | 'trial' } = {},
) {
  return mount(RiskEvidenceDetails, {
    props: { evidence, fallbackRules: options.fallbackRules, context: options.context },
    global: { plugins: [createI18n({
      legacy: false,
      locale: options.locale ?? 'zh',
      messages: {
        zh: { admin: { checkinRisk }, onsiteSupport },
        en: { admin: { checkinRisk: checkinRiskEn }, onsiteSupport: onsiteSupportEn },
      },
    })] },
  })
}

describe('saved risk evidence details', () => {
  it.each(['zh', 'en'] as const)('labels independent trial rules and their time evidence in %s', locale => {
    const messages = locale === 'zh' ? onsiteSupport : onsiteSupportEn
    const evidenceMessages = locale === 'zh' ? checkinRisk : checkinRiskEn
    const codes = ['registration_ip_24h', 'registration_burst', 'usage_ip_association', 'usage_ip_shared'] as const
    const kinds = ['registered_at', 'registration_ip', 'usage_ip', 'window_start', 'claimed_at'] as const
    const view = render(snapshot(codes.map(code => ({
      code, related_user_id: 42, related_email: '42@qq.com',
      items: kinds.map(kind => ({ kind, value: kind.includes('ip') ? '8.8.8.8' : '2026-12-09T01:00:00Z' })),
    }))), { locale, context: 'trial' })
    for (const code of codes) expect(view.text()).toContain(messages.risk[code])
    for (const kind of kinds) expect(view.text()).toContain(evidenceMessages.details.items[kind])
    expect(view.text()).toContain('42@qq.com')
    view.unmount()
  })
  it('shows IP source categories, hashes and invitation while keeping the saved indicator count', () => {
    const view = render(snapshot([{
      code: 'association_browser_ip_invitation',
      related_user_id: 42,
      related_email: 'peer@example.com',
      related_status: 'checkin_awarded',
      related_date: '2026-12-03',
      indicator_count: 4,
      threshold: 4,
      items: [
        { kind: 'registration_ip', value: '8.8.8.8' },
        { kind: 'payment_ip', value: '2001:4860:4860::8888' },
        { kind: 'browser', value: 'hash-first' },
        { kind: 'browser', value: 'hash-second' },
        { kind: 'invited_by' },
        { kind: 'invited_user' },
        { kind: 'common_inviter', user_id: 7, email: 'inviter@example.com' },
      ],
    }]))
    expect(view.findAll('[data-test="risk-evidence-item"]')).toHaveLength(7)
    for (const value of ['peer@example.com', 'ID 42', '2026-12-03', '8.8.8.8', '2001:4860:4860::8888', 'hash-first', 'hash-second', 'inviter@example.com', 'ID 7']) {
      expect(view.text()).toContain(value)
    }
    expect(view.text()).toContain('关联指标 4 项')
    expect(view.text()).toContain('阈值 4 项')
    expect(view.text()).toContain(checkinRisk.details.countingHint)
    expect(view.text()).toContain(checkinRisk.details.items.registration_ip)
    expect(view.text()).toContain(checkinRisk.details.items.payment_ip)
    expect(view.text()).toContain('浏览器指纹哈希')
    expect(view.text()).toContain('关联账号邀请了当前用户')
    expect(view.text()).toContain('当前用户邀请了关联账号')
    expect(view.text()).toContain('共同邀请人')
    expect(view.text()).toContain('当天已获签到奖励')
    expect(view.text()).not.toContain('同一人')
    view.unmount()
  })

  it.each(['zh', 'en'] as const)('labels confirmed groups and each missing indicator in %s', locale => {
    const messages = locale === 'zh' ? checkinRisk : checkinRiskEn
    const view = render(snapshot([{
      code: 'confirmed_identity', items: [{ kind: 'confirmed_identity', value: '82' }],
    }, {
      code: 'browser_missing', items: [{ kind: 'cookie_missing' }, { kind: 'browser_hash_missing' }],
    }, {
      code: 'numeric_qq_required', items: [{ kind: 'email', value: 'unverified@example.com' }],
    }, {
      code: 'checkin_review', review_date: '2026-11-26', review_status: 'pending',
      review_trigger_reason: 'repeated_ip', items: [{ kind: 'legacy_details_missing' }],
    }]), { locale, context: 'trial' })
    expect(view.findAll('[data-test="risk-evidence-rule"]')).toHaveLength(4)
    expect(view.findAll('[data-test="risk-evidence-item"]')).toHaveLength(5)
    for (const kind of ['confirmed_identity', 'cookie_missing', 'browser_hash_missing', 'email'] as const) {
      expect(view.text()).toContain(messages.details.items[kind])
    }
    expect(view.text()).toContain(messages.details.legacyMissing)
    expect(view.text()).toContain(messages.reviewReasons.repeated_ip)
    expect(view.text()).toContain(messages.statuses.pending)
    expect(view.text()).toContain('82')
    expect(view.text()).toContain('unverified@example.com')
    view.unmount()
  })

  it.each(['checkin_awarded', 'checkin_browser_claimed', 'granted', 'pending'] as const)(
    'labels the saved related status %s and preserves the date-only value', related_status => {
      const view = render(snapshot([{
        code: 'browser', related_status, related_date: '2026-12-03', items: [],
      }]))
      expect(view.text()).toContain(checkinRisk.details.relatedStatuses[related_status])
      expect(view.get('time').attributes('datetime')).toBe('2026-12-03')
      expect(view.get('time').text()).toBe('2026-12-03')
      view.unmount()
    },
  )

  it('describes a legacy browser claim as an ownership record', () => {
    const view = render(snapshot([{
      code: 'browser', related_status: 'checkin_browser_claimed', items: [],
    }]))
    expect(view.text()).toContain('同浏览器当天已有签到占用记录')
    expect(view.text()).not.toContain('领奖')
    expect(view.text()).not.toContain('已获签到奖励')
    view.unmount()
  })

  it.each([undefined, null])('keeps known historical rules and owner fallback (%s)', evidence => {
    const view = render(evidence, { fallbackRules: [{
      code: 'repeated_ip', related_email: 'owner@example.com', items: [],
    }] })
    expect(view.text()).toContain('该历史记录未保存逐项证据')
    expect(view.text()).toContain(checkinRisk.reviewReasons.repeated_ip)
    expect(view.text()).toContain('owner@example.com')
    expect(view.findAll('[data-test="risk-evidence-item"]')).toHaveLength(0)
    view.unmount()
  })

  it('uses an empty snapshot without importing current fallback reasons', () => {
    const view = render(snapshot([]), { fallbackRules: [{ code: 'browser', items: [] }] })
    expect(view.text()).toContain(checkinRisk.details.noRules)
    expect(view.text()).not.toContain(checkinRisk.details.legacyMissing)
    expect(view.findAll('[data-test="risk-evidence-rule"]')).toHaveLength(0)
    view.unmount()
  })

  it('keeps an explicit zero count and threshold', () => {
    const view = render(snapshot([{ code: 'association_ip', indicator_count: 0, threshold: 0, items: [] }]))
    expect(view.text()).toContain('关联指标 0 项')
    expect(view.text()).toContain('阈值 0 项')
    view.unmount()
  })

  it.each([
    { code: 'browser', items: [] },
    { code: 'confirmed_identity', items: [] },
    { code: 'checkin_review', review_trigger_reason: 'browser', items: [] },
    { code: 'checkin_review', review_trigger_reason: 'confirmed_identity', items: [] },
  ])('keeps fixed-rule counts without association counting instructions ($code $review_trigger_reason)', rule => {
    const view = render(snapshot([{ ...rule, indicator_count: 1, threshold: 1 }]), { context: 'trial' })
    expect(view.text()).toContain('关联指标 1 项')
    expect(view.text()).toContain('阈值 1 项')
    expect(view.text()).not.toContain(checkinRisk.details.countingHint)
    view.unmount()
  })

  it.each([
    { code: 'association_ip', items: [] },
    { code: 'checkin_review', review_trigger_reason: 'association_browser_ip', items: [] },
  ])('explains association counts for $code $review_trigger_reason', rule => {
    const view = render(snapshot([{ ...rule, indicator_count: 3, threshold: 3 }]), { context: 'trial' })
    expect(view.text()).toContain(checkinRisk.details.countingHint)
    view.unmount()
  })

  it.each(['cookie_missing', 'browser_hash_missing', 'legacy_details_missing'] as const)(
    'shows the %s label without its boolean marker', kind => {
      const view = render(snapshot([{ code: 'browser_missing', items: [{ kind, value: 'true' }] }]), { context: 'trial' })
      const label = kind === 'legacy_details_missing' ? checkinRisk.details.legacyMissing : checkinRisk.details.items[kind]
      expect(view.get('[data-test="risk-evidence-item"]').text()).toBe(label)
      view.unmount()
    },
  )

  it.each([snapshot([]), undefined, null])('uses the normal no-risk trial state for empty evidence (%s)', evidence => {
    const view = render(evidence, { context: 'trial' })
    expect(view.text()).toBe(onsiteSupport.admin.noRisk)
    expect(view.text()).not.toContain(checkinRisk.details.legacyMissing)
    view.unmount()
  })

  it('escapes backend-provided fields and uses a human fallback for unknown codes', () => {
    const unsafe = '<img src=x onerror="alert(1)">'
    const view = render(snapshot([{
      code: unsafe, related_email: unsafe, related_status: unsafe, related_date: unsafe,
      review_date: unsafe, review_status: unsafe, review_trigger_reason: unsafe,
      items: [{ kind: 'ip', value: unsafe }, { kind: 'common_inviter', email: unsafe }],
    }]), { context: 'trial' })
    expect(view.text()).toContain(unsafe)
    expect(view.text()).toContain(onsiteSupport.risk.other)
    expect(view.find('img').exists()).toBe(false)
    expect(view.find('script').exists()).toBe(false)
    view.unmount()
  })
})
