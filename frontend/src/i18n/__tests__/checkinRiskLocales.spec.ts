import { describe, expect, it } from 'vitest'
import en from '../locales/en/admin/checkinRisk'
import zh from '../locales/zh/admin/checkinRisk'

describe.each([
  ['en', en, [/shared browser/i, /\bIP\b/i, /invitation relationship/i]],
  ['zh', zh, [/同浏览器/, /共用 IP/, /邀请关联/]],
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
    const label = messages.reviewReasons[reason]
    categories.forEach((category, index) => {
      expect(category.test(label)).toBe((included as readonly number[]).includes(index))
    })
    expect(label).toContain(_locale === 'en' ? 'same Beijing day' : '同一北京时间日期')
  })

  it('preserves the legacy browser and confirmed identity reasons', () => {
    expect(messages.reviewReasons.browser).toBeTruthy()
    expect(messages.reviewReasons.confirmed_identity).toBeTruthy()
    expect(messages.reviewReasons.invitation_registration_ip).toBeTruthy()
    expect(messages.reviewReasons.repeated_ip).toBeTruthy()
  })
})

it('explains distinct indicator counting, pair scope, defaults and strict-mode identity groups in both languages', () => {
  expect(en.association_thresholdHint).toContain('Each distinct public IP counts once')
  expect(en.association_thresholdHint).toContain('a shared browser counts once')
  expect(en.association_thresholdHint).toContain('direct invitation or a common inviter counts once')
  expect(en.association_thresholdHint).toContain('Default 6, range 1–100')
  expect(en.association_thresholdHint).toContain('IP sources are deduplicated')
  expect(en.checkinProtectionHint).toContain('A shared browser is optional')
  expect(en.association_require_browserHint).toBe('Check-in counts matching indicators, with a shared browser counting once.')
  expect(en.strictHint).toContain('one reward per group per Beijing day')
  expect(en.strictHint).toContain('allowlist remain exempt')
  expect(en.checkin_modeHint).toContain('same account pair')
  expect(en.checkin_modeHint).toContain('Evidence from different account pairs is never combined')
  expect(zh.association_thresholdHint).toContain('每个不同公网 IP 计一项')
  expect(zh.association_thresholdHint).toContain('同浏览器计一项')
  expect(zh.association_thresholdHint).toContain('直接邀请或共同邀请人合计一项')
  expect(zh.association_thresholdHint).toContain('默认 6 项，可设置 1–100 项')
  expect(zh.association_thresholdHint).toContain('同一 IP 跨来源去重')
  expect(zh.checkinProtectionHint).toContain('无须同浏览器')
  expect(zh.association_require_browserHint).toContain('同浏览器计一项')
  expect(zh.strictHint).toContain('每组每日一份奖励')
  expect(zh.strictHint).toContain('白名单持续豁免')
  expect(zh.checkin_modeHint).toContain('同一对账号')
  expect(zh.checkin_modeHint).toContain('不同账号对的证据不会合并计算')
})
