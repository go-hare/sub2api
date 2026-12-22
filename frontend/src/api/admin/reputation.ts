import { apiClient } from '../client'

export interface ReputationTier {
  id: string
  name: string
  score: number
}

export interface ReputationEventRule {
  enabled: boolean
  delta: number
  threshold_amount?: number
  points_per_threshold?: number
}

export interface ReputationAccountStats {
  total_accounts: number
  unbound_accounts: number
  tier_counts: Record<string, number>
}

export interface ReputationSettings {
  enabled: boolean
  initial_score: number
  tiers: ReputationTier[]
  events: Record<string, ReputationEventRule>
  stats?: ReputationAccountStats
}

export interface ReputationScoreLog {
  id: number
  user_id: number
  user_email?: string
  username?: string
  event: string
  delta: number
  score_before: number
  score_after: number
  request_id?: string
  account_id?: number | null
  account_name?: string
  amount?: number | null
  actor_admin_id?: number | null
  actor_admin_email?: string
  reason?: string
  created_at: string
}

export interface ReputationScoreLogListResponse {
  items: ReputationScoreLog[]
  total: number
  page: number
  page_size: number
  pages: number
}

export interface ReputationScoreLogQuery {
  user_id?: number
  search?: string
  event?: string
  page?: number
  page_size?: number
}

export async function getSettings(): Promise<ReputationSettings> {
  const { data } = await apiClient.get<ReputationSettings>('/admin/reputation/settings')
  return data
}

export async function updateSettings(payload: Omit<ReputationSettings, 'stats'>): Promise<ReputationSettings> {
  const { data } = await apiClient.put<ReputationSettings>('/admin/reputation/settings', payload)
  return data
}

export async function updateUserScore(
  userId: number,
  payload: { score: number; reason?: string }
): Promise<{ reputation_score: number; reputation_tier?: ReputationTier | null }> {
  const { data } = await apiClient.put<{ reputation_score: number; reputation_tier?: ReputationTier | null }>(
    `/admin/reputation/users/${userId}`,
    payload
  )
  return data
}

export async function listLogs(params?: ReputationScoreLogQuery): Promise<ReputationScoreLogListResponse> {
  const { data } = await apiClient.get<ReputationScoreLogListResponse>('/admin/reputation/logs', { params })
  return data
}

export const reputationAPI = {
  getSettings,
  updateSettings,
  updateUserScore,
  listLogs
}

export default reputationAPI
