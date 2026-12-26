import type { TempUnschedulableScope } from '@/types'

export interface TempUnschedRuleForm {
  error_code: number | null
  keywords: string
  duration_minutes: number | null
  description: string
  scope: TempUnschedulableScope
}
