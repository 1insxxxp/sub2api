export interface RiskReviewEvidence {
  version: number
  captured_at: string
  rules: RiskEvidenceRule[]
}

export interface RiskEvidenceRule {
  code: string
  related_user_id?: number
  related_email?: string
  related_status?: string
  related_date?: string
  indicator_count?: number
  threshold?: number
  review_date?: string
  review_status?: string
  review_trigger_reason?: string
  items: RiskEvidenceItem[]
}

export interface RiskEvidenceItem {
  kind: string
  value?: string
  user_id?: number
  email?: string
}
