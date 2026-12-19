import { describe, expect, it } from 'vitest'
import en from '../locales/en/admin/checkinRisk'
import zh from '../locales/zh/admin/checkinRisk'

describe.each([
  ['en', en, ['Shared browser', 'IP', 'direct invitation']],
  ['zh', zh, ['同浏览器', 'IP', '直接邀请']],
] as const)('check-in risk copy (%s)', (_locale, messages, categories) => {
  it.each([
    ['association_browser', [0]],
    ['association_ip', [1]],
    ['association_invitation', [2]],
    ['association_browser_ip', [0, 1]],
    ['association_browser_invitation', [0, 2]],
    ['association_ip_invitation', [1, 2]],
    ['association_browser_ip_invitation', [0, 1, 2]],
  ] as const)('labels the actual evidence snapshot for %s', (reason, included) => {
    const label = messages.reviewReasons[reason].toLowerCase()
    categories.forEach((category, index) => {
      expect(label.includes(category.toLowerCase())).toBe((included as readonly number[]).includes(index))
    })
    expect(label).toContain(_locale === 'en' ? 'same beijing day' : '同一北京时间日期')
  })

  it('preserves the legacy browser and confirmed identity reasons', () => {
    expect(messages.reviewReasons.browser).toBeTruthy()
    expect(messages.reviewReasons.confirmed_identity).toBeTruthy()
    expect(messages.reviewReasons.invitation_registration_ip).toBeTruthy()
    expect(messages.reviewReasons.repeated_ip).toBeTruthy()
  })
})

it('explains category counting, pair scope, defaults and strict-mode identity groups in both languages', () => {
  expect(en.association_thresholdHint).toContain('one IP category in total')
  expect(en.association_thresholdHint).toContain('same two accounts')
  expect(en.association_thresholdHint).toContain('registration, login, payment, usage, or check-in')
  expect(en.association_require_browserHint).toContain('Defaults: 2 categories with shared browser required')
  expect(en.strictHint).toContain('one reward per group per Beijing day')
  expect(en.checkin_modeHint).toContain('Evidence from different account pairs is never combined')
  expect(zh.association_thresholdHint).toContain('合计只算一类 IP 关联')
  expect(zh.association_thresholdHint).toContain('同一对账号')
  expect(zh.association_thresholdHint).toContain('注册、登录、支付、使用或签到')
  expect(zh.association_require_browserHint).toContain('默认 2 类且必须包含同浏览器')
  expect(zh.strictHint).toContain('每组每日一份奖励')
  expect(zh.checkin_modeHint).toContain('不同账号对的证据不会合并计算')
})
