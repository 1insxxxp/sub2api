/**
 * Admin API barrel export
 * Centralized exports for all admin API modules
 */

import dashboardAPI from './dashboard'
import usersAPI from './users'
import groupsAPI from './groups'
import modelRankingAPI from './modelRanking'
import accountsAPI from './accounts'
import proxiesAPI from './proxies'
import redeemAPI from './redeem'
import promoAPI from './promo'
import announcementsAPI from './announcements'
import settingsAPI from './settings'
import systemAPI from './system'
import subscriptionsAPI from './subscriptions'
import usageAPI from './usage'
import geminiAPI from './gemini'
import antigravityAPI from './antigravity'
import grokAPI from './grok'
import cnProvidersAPI from './cnProviders'
import userAttributesAPI from './userAttributes'
import opsAPI from './ops'
import errorPassthroughAPI from './errorPassthrough'
import dataManagementAPI from './dataManagement'
import apiKeysAPI from './apiKeys'
import scheduledTestsAPI from './scheduledTests'
import backupAPI from './backup'
import tlsFingerprintProfileAPI from './tlsFingerprintProfile'
import channelsAPI from './channels'
import channelMonitorAPI from './channelMonitor'
import channelMonitorTemplateAPI from './channelMonitorTemplate'
import adminPaymentAPI from './payment'
import affiliatesAPI from './affiliates'
import riskControlAPI from './riskControl'
import adminComplianceAPI from './compliance'
import checkinsAPI from './checkins'
import auditAPI from './audit'
import subAdminCommissionAPI from './subAdminCommission'
import pluginsAPI from './plugins'
import lotteryAPI from './lottery'

/**
 * Unified admin API object for convenient access
 */
export const adminAPI = {
  dashboard: dashboardAPI,
  users: usersAPI,
  groups: groupsAPI,
  modelRanking: modelRankingAPI,
  accounts: accountsAPI,
  proxies: proxiesAPI,
  redeem: redeemAPI,
  promo: promoAPI,
  announcements: announcementsAPI,
  settings: settingsAPI,
  system: systemAPI,
  subscriptions: subscriptionsAPI,
  usage: usageAPI,
  gemini: geminiAPI,
  antigravity: antigravityAPI,
  grok: grokAPI,
  cnProviders: cnProvidersAPI,
  userAttributes: userAttributesAPI,
  ops: opsAPI,
  errorPassthrough: errorPassthroughAPI,
  dataManagement: dataManagementAPI,
  apiKeys: apiKeysAPI,
  scheduledTests: scheduledTestsAPI,
  backup: backupAPI,
  tlsFingerprintProfiles: tlsFingerprintProfileAPI,
  channels: channelsAPI,
  channelMonitor: channelMonitorAPI,
  channelMonitorTemplate: channelMonitorTemplateAPI,
  payment: adminPaymentAPI,
  affiliates: affiliatesAPI,
  riskControl: riskControlAPI,
  compliance: adminComplianceAPI,
  checkins: checkinsAPI,
  audit: auditAPI,
  subAdminCommission: subAdminCommissionAPI,
  plugins: pluginsAPI,
  lottery: lotteryAPI
}

export {
  dashboardAPI,
  usersAPI,
  groupsAPI,
  modelRankingAPI,
  accountsAPI,
  proxiesAPI,
  redeemAPI,
  promoAPI,
  announcementsAPI,
  settingsAPI,
  systemAPI,
  subscriptionsAPI,
  usageAPI,
  geminiAPI,
  antigravityAPI,
  grokAPI,
  cnProvidersAPI,
  userAttributesAPI,
  opsAPI,
  errorPassthroughAPI,
  dataManagementAPI,
  apiKeysAPI,
  scheduledTestsAPI,
  backupAPI,
  tlsFingerprintProfileAPI,
  channelsAPI,
  channelMonitorAPI,
  channelMonitorTemplateAPI,
  adminPaymentAPI,
  affiliatesAPI,
  riskControlAPI,
  adminComplianceAPI,
  checkinsAPI,
  auditAPI,
  subAdminCommissionAPI,
  pluginsAPI,
  lotteryAPI
}

export default adminAPI

// Re-export types used by components
export type { AuditLog, AuditLogQuery, AuditLogListResponse } from './audit'
export type {
  SubAdminCommissionSettings,
  UpdateSubAdminCommissionSettingsRequest,
  SubAdminCommissionGrant,
  ReplaceSubAdminCommissionGrantsRequest,
  SubAdminCommissionCalendarDay,
  SubAdminCommissionMonthlyGroup,
  SubAdminCommissionMonthlyReport,
  SubAdminCommissionDayGroup,
  SubAdminCommissionExclusion,
  SubAdminCommissionMember,
  CommissionMembershipList,
  CommissionMembershipQuery,
  CommissionExclusionsQuery,
  WorkbenchCommissionCalendarQuery
} from './subAdminCommission'
export type { BalanceHistoryItem, BalanceRefundOptions, RefundableRecharge } from './users'
export type { ErrorPassthroughRule, CreateRuleRequest, UpdateRuleRequest } from './errorPassthrough'
export type { BackupAgentHealth, DataManagementConfig } from './dataManagement'
export type { TLSFingerprintProfile, CreateProfileRequest, UpdateProfileRequest } from './tlsFingerprintProfile'
export type { ContentModerationConfig, ContentModerationLog, ModerationMode } from './riskControl'
export type {
  AdminCheckinConfig,
  AdminCheckinStats,
  AdminCheckinRecord,
  AdminCheckinBlacklistEntry,
  AddCheckinBlacklistRequest,
  AdminCheckinRewardCampaign,
  CheckinRewardCampaignStatus,
  CheckinRewardCampaignLifecycle,
  CreateCheckinRewardCampaignRequest,
  UpdateCheckinRewardCampaignRequest,
  CopyCheckinRewardCampaignRequest,
  DeleteCheckinRewardCampaignResponse,
  CheckinRewardTier,
  CheckinStreakRule,
  CheckinRewardPreview
} from './checkins'
export type {
  PluginInstallation,
  PluginCompatibility,
  PluginUISession,
  PluginTestResult
} from './plugins'
