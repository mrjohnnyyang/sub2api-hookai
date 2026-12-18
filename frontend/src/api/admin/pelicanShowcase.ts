import { apiClient } from '../client'

export interface PelicanShowcaseItem {
  id: string
  model: string
  title: string
  created_at: string
  duration_ms: number
  first_token_ms: number
  status: string
  group_id: number
  group_name: string
  account_id: number
  account_name: string
  account_plan: string
  account_iq: string
  html_file: string
  bytes: number
  render_url?: string
  html?: string
}

export interface PelicanShowcaseGroup {
  model: string
  items: PelicanShowcaseItem[]
}

export interface PelicanShowcaseListResponse {
  interval_minutes: number
  models: string[]
  next_model: string
  running: boolean
  running_model: string
  last_run_at: string
  last_model: string
  last_error: string
  total_count: number
  groups: PelicanShowcaseGroup[]
}

export interface PelicanTriggerResponse {
  accepted: boolean
  already_running: boolean
  model?: string
  running_model?: string
}

export async function listPelicanShowcase(params?: {
  per_model?: number
  include_html?: boolean
  asAdmin?: boolean
}): Promise<PelicanShowcaseListResponse> {
  const endpoint = params?.asAdmin ? '/admin/hookai-pelican-showcase' : '/hookai-pelican-showcase'
  const { data } = await apiClient.get<PelicanShowcaseListResponse>(endpoint, {
    params: {
      per_model: params?.per_model ?? 5,
      include_html: params?.include_html === false ? '0' : '1',
    },
  })
  return data
}

export async function getPelicanShowcaseHTML(
  id: string,
  asAdmin = false
): Promise<{ id: string; html: string }> {
  const prefix = asAdmin ? '/admin/hookai-pelican-showcase' : '/hookai-pelican-showcase'
  const { data } = await apiClient.get<{ id: string; html: string }>(
    `${prefix}/${encodeURIComponent(id)}/html`
  )
  return data
}

export async function triggerPelicanShowcase(model = ''): Promise<PelicanTriggerResponse> {
  const { data } = await apiClient.post<PelicanTriggerResponse>('/admin/hookai-pelican-showcase/trigger', {
    model,
  })
  return data
}

export const pelicanShowcaseAPI = {
  list: listPelicanShowcase,
  getHTML: getPelicanShowcaseHTML,
  trigger: triggerPelicanShowcase,
}

export default pelicanShowcaseAPI

export interface PelicanSettingsResponse {
  interval_minutes: number
  updated_at: string
}

export const PELICAN_INTERVAL_OPTIONS = [
  { value: 30, label: '每 30 分钟' },
  { value: 60, label: '每 1 小时' },
  { value: 120, label: '每 2 小时' },
  { value: 360, label: '每 6 小时' },
  { value: 10, label: '每 10 分钟' },
  { value: 0, label: '暂停自动' },
] as const

export async function updatePelicanShowcaseSettings(
  intervalMinutes: number
): Promise<PelicanSettingsResponse> {
  const { data } = await apiClient.put<PelicanSettingsResponse>('/admin/hookai-pelican-showcase/settings', {
    interval_minutes: intervalMinutes,
  })
  return data
}
