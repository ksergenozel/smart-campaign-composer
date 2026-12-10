import type { AudiencePreview } from './audience'
import type { Draft } from './drafts'
import type { Routing } from '../languages'
import type { Channel } from '../channels'

export const steps = [
  'brief',
  'audience',
  'content',
  'approval',
  'delivery',
] as const
export type Step = (typeof steps)[number]

export type CampaignDraft = {
  brief?: string
  preview?: AudiencePreview
  routing?: Routing
  channels?: Channel[]
  abTest?: boolean
  completed?: Record<string, Draft>
  edited?: Record<string, Draft>
}

export type CampaignStatus =
  | 'draft'
  | 'approved'
  | 'scheduled'
  | 'sending'
  | 'completed'
  | 'completed_with_issues'

type CampaignRecord = {
  id: string
  title: string
  step: Step
  version: number
  created_at: string | null
  updated_at: string
  approval_id?: string
  delivery_id?: string
}
export type CampaignSummary = CampaignRecord & { status: CampaignStatus }
export type Campaign = CampaignRecord & { draft: CampaignDraft }

async function fetchJSON<T>(path: string, options?: RequestInit): Promise<T> {
  const response = await fetch(path, options)
  if (response.status === 409)
    throw new Error('Kampanya değişti. Güncel kaydı açmadan üzerine yazılmaz.')
  if (response.status === 404) throw new Error('Kampanya bulunamadı.')
  if (!response.ok)
    throw new Error('Kampanya kaydına erişilemedi. Tekrar dene.')
  return response.json()
}

export function getConfig() {
  return fetchJSON<{ mode: 'demo' | 'claude' }>('/api/workspace/config')
}
export function listCampaigns() {
  return fetchJSON<{ campaigns: CampaignSummary[] }>('/api/campaigns')
}
export function createCampaign() {
  return fetchJSON<Campaign>('/api/campaigns', { method: 'POST' })
}
export function getCampaign(id: string) {
  return fetchJSON<Campaign>(`/api/campaigns/${encodeURIComponent(id)}`)
}
export async function deleteDraft(campaign: CampaignSummary): Promise<void> {
  const response = await fetch(
    `/api/campaigns/${encodeURIComponent(campaign.id)}?version=${campaign.version}`,
    { method: 'DELETE' },
  )
  if (response.status === 409)
    throw new Error(
      'Taslak değişti veya onaylandı. Listeyi yenile ve tekrar dene.',
    )
  if (!response.ok) throw new Error('Taslak silinemedi. Tekrar dene.')
}

export function saveCampaign(
  id: string,
  version: number,
  title: string,
  step: Step,
  draft: CampaignDraft,
) {
  return fetchJSON<Campaign>(`/api/campaigns/${encodeURIComponent(id)}`, {
    method: 'PUT',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ version, title, step, draft }),
  })
}
