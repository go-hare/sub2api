import { computed, ref } from 'vue'
import { reputationAPI, type ReputationSettings, type ReputationTier } from '@/api/admin/reputation'

const sharedSettings = ref<ReputationSettings | null>(null)
const sharedLoading = ref(false)
let loadedAt = 0
const CACHE_TTL_MS = 30_000
let inflight: Promise<ReputationSettings | null> | null = null

export function floorReputationTier(tiers: ReputationTier[], score: number): ReputationTier | null {
  if (!tiers.length) return null
  const clamped = Math.max(0, Math.min(100, Math.round(score)))
  let best: ReputationTier | null = null
  let lowest: ReputationTier | null = null
  for (const tier of tiers) {
    if (!lowest || tier.score < lowest.score) {
      lowest = tier
    }
    if (tier.score <= clamped && (!best || tier.score > best.score)) {
      best = tier
    }
  }
  return best || lowest
}

export function defaultReputationScoreEnabledForType(accountType?: string): boolean {
  const normalized = (accountType || '').trim()
  return normalized === 'oauth' || normalized === 'setup-token'
}

export function useReputationSettings() {
  const load = async (force = false): Promise<ReputationSettings | null> => {
    if (!force && sharedSettings.value && Date.now() - loadedAt < CACHE_TTL_MS) {
      return sharedSettings.value
    }
    if (!force && inflight) {
      return inflight
    }
    sharedLoading.value = true
    inflight = reputationAPI
      .getSettings()
      .then((data) => {
        sharedSettings.value = data
        loadedAt = Date.now()
        return data
      })
      .catch(() => sharedSettings.value)
      .finally(() => {
        sharedLoading.value = false
        inflight = null
      })
    return inflight
  }

  const setSettings = (next: ReputationSettings | null) => {
    sharedSettings.value = next
    loadedAt = next ? Date.now() : 0
  }

  const invalidate = () => {
    sharedSettings.value = null
    loadedAt = 0
  }

  const enabled = computed(() => Boolean(sharedSettings.value?.enabled))
  const tiers = computed(() => sharedSettings.value?.tiers ?? [])
  const initialScore = computed(() => sharedSettings.value?.initial_score ?? 60)
  const defaultTierId = computed(() => {
    const tier = floorReputationTier(tiers.value, initialScore.value)
    return tier?.id ?? ''
  })

  return {
    settings: sharedSettings,
    loading: sharedLoading,
    enabled,
    tiers,
    initialScore,
    defaultTierId,
    load,
    setSettings,
    invalidate
  }
}
