import { apiClient } from '../client'
import type { PaginatedResponse } from '@/types'

export interface SubAdminCommissionSettings {
  commission_rate: number
}

export interface UpdateSubAdminCommissionSettingsRequest {
  commission_rate: number
}

export interface SubAdminCommissionGrant {
  id: number
  sub_admin_id: number
  sub_admin_email?: string
  group_id: number
  group_name: string
  granted_date: string
  enabled: boolean
  created_at: string
  updated_at: string
}

export interface ReplaceSubAdminCommissionGrantsRequest {
  group_ids: number[]
}

export interface SubAdminCommissionCalendarDay {
  date: string
  enabled: boolean
  actual_cost: number
  commission_amount: number
}

export interface SubAdminCommissionMonthlyGroup {
  group_id: number
  group_name: string
  days: SubAdminCommissionCalendarDay[]
}

export interface SubAdminCommissionMonthlyReport {
  days: SubAdminCommissionCalendarDay[]
  groups: SubAdminCommissionMonthlyGroup[]
}

export interface SubAdminCommissionDayGroup {
  group_id: number
  group_name: string
  requests: number
  total_tokens: number
  actual_cost: number
  commission_amount: number
}

export type CommissionMembershipList = 'exclusions' | 'inclusions'

export interface SubAdminCommissionMember {
  id: number
  user_id: number
  user_email: string
  username: string
  notes: string
  started_at: string
}

export type SubAdminCommissionExclusion = SubAdminCommissionMember

export interface CommissionMembershipQuery {
  page?: number
  page_size?: number
}

export type CommissionExclusionsQuery = CommissionMembershipQuery

export interface WorkbenchCommissionCalendarQuery {
  month?: string
}

export async function getSettings(): Promise<SubAdminCommissionSettings> {
  const { data } = await apiClient.get<SubAdminCommissionSettings>(
    '/admin/sub-admin-commissions/settings'
  )
  return data
}

export async function updateSettings(
  payload: UpdateSubAdminCommissionSettingsRequest
): Promise<SubAdminCommissionSettings> {
  const { data } = await apiClient.put<SubAdminCommissionSettings>(
    '/admin/sub-admin-commissions/settings',
    payload
  )
  return data
}

export async function listGrants(): Promise<SubAdminCommissionGrant[]> {
  const { data } = await apiClient.get<SubAdminCommissionGrant[]>(
    '/admin/sub-admin-commissions/grants'
  )
  return data
}

export async function replaceGrants(
  payload: ReplaceSubAdminCommissionGrantsRequest
): Promise<SubAdminCommissionGrant[]> {
  const { data } = await apiClient.put<SubAdminCommissionGrant[]>(
    '/admin/sub-admin-commissions/grants',
    payload
  )
  return data
}

export async function getWorkbenchGrants(): Promise<SubAdminCommissionGrant[]> {
  const { data } = await apiClient.get<SubAdminCommissionGrant[]>(
    '/admin/workbench/commission/grants'
  )
  return data
}

export async function getWorkbenchCalendar(
  query: WorkbenchCommissionCalendarQuery = {}
): Promise<SubAdminCommissionCalendarDay[]> {
  const { data } = await apiClient.get<SubAdminCommissionCalendarDay[]>(
    '/admin/workbench/commission/calendar',
    { params: query }
  )
  return data
}

export async function getWorkbenchDayGroups(
  date: string
): Promise<SubAdminCommissionDayGroup[]> {
  const { data } = await apiClient.get<SubAdminCommissionDayGroup[]>(
    `/admin/workbench/commission/days/${date}/groups`
  )
  return data
}

export async function getWorkbenchMonthlyReport(
  query: WorkbenchCommissionCalendarQuery = {}
): Promise<SubAdminCommissionMonthlyReport> {
  const { data } = await apiClient.get<SubAdminCommissionMonthlyReport>(
    '/admin/workbench/commission/monthly-report',
    { params: query }
  )
  return data
}

function membershipAPI(list: CommissionMembershipList) {
  const path = `/admin/sub-admin-commissions/${list}`
  return {
    async list(query: CommissionMembershipQuery = {}) {
      const { data } = await apiClient.get<PaginatedResponse<SubAdminCommissionMember>>(path, { params: query })
      return data
    },
    async getUserIDs(userIDs: number[], config?: { signal?: AbortSignal }) {
      const { data } = await apiClient.get<{ user_ids: number[] }>(`${path}/status`, {
        params: { user_ids: userIDs.join(',') },
        signal: config?.signal
      })
      return data.user_ids
    },
    async add(payload: { user_id: number }) {
      const { data } = await apiClient.post<SubAdminCommissionMember>(path, payload)
      return data
    },
    async remove(userID: number) {
      await apiClient.delete<{ message: string }>(`${path}/${userID}`)
    }
  }
}

export const {
  list: listExclusions, getUserIDs: getExcludedUserIDs, add: addExclusion, remove: removeExclusion
} = membershipAPI('exclusions')

export const {
  list: listInclusions, getUserIDs: getIncludedUserIDs, add: addInclusion, remove: removeInclusion
} = membershipAPI('inclusions')

export const subAdminCommissionAPI = {
  getSettings,
  updateSettings,
  listGrants,
  replaceGrants,
  getWorkbenchGrants,
  getWorkbenchCalendar,
  getWorkbenchMonthlyReport,
  getWorkbenchDayGroups,
  listExclusions,
  getExcludedUserIDs,
  addExclusion,
  removeExclusion,
  listInclusions,
  getIncludedUserIDs,
  addInclusion,
  removeInclusion,
}

export default subAdminCommissionAPI
