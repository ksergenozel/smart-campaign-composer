import { onMounted, onUnmounted, ref } from 'vue'
import {
  createCampaign,
  getCampaign,
  getConfig,
  listCampaigns,
  saveCampaign,
  steps,
  type Campaign,
  type CampaignDraft,
  type CampaignSummary,
  type Step,
} from './api/campaigns'

export const stepLabels: Record<Step, string> = {
  brief: 'Brief',
  audience: 'Kitle',
  content: 'İçerik',
  approval: 'Önizleme ve Onay',
  delivery: 'Gönderim',
}

export function useWorkspace() {
  const campaign = ref<Campaign>()
  const campaigns = ref<CampaignSummary[]>([])
  const mode = ref<'demo' | 'claude'>()
  const loading = ref(true)
  const error = ref('')
  const requestedStep = ref<Step>()
  let navigation = 0

  async function readPath() {
    const run = ++navigation
    loading.value = true
    error.value = ''
    requestedStep.value = undefined
    try {
      const [, scope, id, step] = location.pathname.split('/')
      if (scope === 'kampanyalar' && id) {
        const next = await getCampaign(id)
        if (run !== navigation) return
        requestedStep.value = steps.find((item) => item === step)
        campaign.value = next
      } else {
        const next = await listCampaigns()
        if (run !== navigation) return
        campaigns.value = next.campaigns
        campaign.value = undefined
      }
    } catch (cause) {
      if (run !== navigation) return
      campaign.value = undefined
      error.value =
        cause instanceof Error ? cause.message : 'Kampanyalar yüklenemedi.'
    } finally {
      if (run === navigation) loading.value = false
    }
  }

  function open(id?: string) {
    history.pushState(null, '', id ? `/kampanyalar/${id}` : '/')
    void readPath()
  }

  async function create() {
    if (loading.value) return
    loading.value = true
    error.value = ''
    try {
      const next = await createCampaign()
      open(next.id)
    } catch (cause) {
      loading.value = false
      error.value =
        cause instanceof Error ? cause.message : 'Kampanya oluşturulamadı.'
    }
  }

  onMounted(() => {
    void getConfig()
      .then((result) => {
        mode.value = result.mode
      })
      .catch(() => {})
    void readPath()
    window.addEventListener('popstate', readPath)
  })
  onUnmounted(() => window.removeEventListener('popstate', readPath))
  return {
    campaign,
    campaigns,
    mode,
    loading,
    error,
    requestedStep,
    open,
    create,
    readPath,
  }
}

export function campaignPath(id: string, step: Step) {
  return `/kampanyalar/${id}/${step}`
}

export function useCampaignSave(
  get: () => {
    campaign: Campaign
    draft: CampaignDraft
    step: Step
    title: string
  },
  saved: (campaign: Campaign) => void,
) {
  const state = ref<'saved' | 'pending' | 'error'>('saved')
  const error = ref('')
  let timer: ReturnType<typeof setTimeout> | undefined
  let queued = false
  let active: Promise<boolean> | undefined

  async function flush(): Promise<boolean> {
    clearTimeout(timer)
    if (active) {
      const ok = await active
      if (!ok) return false
      return flush()
    }
    if (!queued) return state.value !== 'error'
    queued = false
    const { campaign, draft, step, title } = get()
    active = saveCampaign(campaign.id, campaign.version, title, step, draft)
      .then((result) => {
        saved(result)
        if (!queued) state.value = 'saved'
        return true
      })
      .catch((cause: unknown) => {
        state.value = 'error'
        error.value =
          cause instanceof Error ? cause.message : 'Taslak kaydedilemedi.'
        return false
      })
    const ok = await active
    active = undefined
    return ok
  }

  function queue() {
    queued = true
    state.value = 'pending'
    error.value = ''
    clearTimeout(timer)
    timer = setTimeout(() => void flush(), 350)
  }
  onUnmounted(() => {
    if (queued) void flush()
    else clearTimeout(timer)
  })
  return { state, error, queue, flush }
}
