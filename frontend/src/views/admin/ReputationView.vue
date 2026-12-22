<template>
  <AppLayout>
    <div class="space-y-6">
      <div v-if="loading" class="flex items-center justify-center py-16">
        <div class="h-8 w-8 animate-spin rounded-full border-b-2 border-primary-600"></div>
      </div>

      <template v-else>
        <!-- Header -->
        <div class="flex flex-col gap-4 lg:flex-row lg:items-center lg:justify-between">
          <div>
            <h1 class="text-2xl font-semibold text-gray-900 dark:text-white">{{ t('admin.reputation.title') }}</h1>
            <p class="mt-1 text-sm text-gray-500 dark:text-gray-400">{{ t('admin.reputation.description') }}</p>
          </div>
          <div class="flex items-center gap-2">
            <button type="button" class="btn btn-primary" :disabled="saving" @click="handleSave">
              {{ saving ? t('admin.reputation.saving') : t('admin.reputation.save') }}
            </button>
          </div>
        </div>

        <!-- Unbound account warning -->
        <div
          v-if="stats && stats.unbound_accounts > 0"
          class="rounded-xl border border-amber-200 bg-amber-50 px-4 py-3 text-sm text-amber-800 dark:border-amber-800/60 dark:bg-amber-900/20 dark:text-amber-200"
        >
          {{ t('admin.reputation.unboundWarning', { count: stats.unbound_accounts }) }}
        </div>

        <!-- Stats cards -->
        <div v-if="stats" class="grid grid-cols-1 gap-3 md:grid-cols-3">
          <div class="rounded-xl border border-gray-100 bg-white px-4 py-3 shadow-sm dark:border-dark-700 dark:bg-dark-800">
            <p class="text-xs font-medium text-gray-500 dark:text-gray-400">{{ t('admin.reputation.statsTotal') }}</p>
            <p class="mt-1 text-2xl font-semibold text-gray-900 dark:text-white">{{ stats.total_accounts }}</p>
          </div>
          <div class="rounded-xl border border-gray-100 bg-white px-4 py-3 shadow-sm dark:border-dark-700 dark:bg-dark-800">
            <p class="text-xs font-medium text-gray-500 dark:text-gray-400">{{ t('admin.reputation.statsUnbound') }}</p>
            <p
              class="mt-1 text-2xl font-semibold"
              :class="stats.unbound_accounts > 0 ? 'text-amber-600 dark:text-amber-400' : 'text-emerald-600 dark:text-emerald-400'"
            >
              {{ stats.unbound_accounts }}
            </p>
          </div>
          <div class="rounded-xl border border-gray-100 bg-white px-4 py-3 shadow-sm dark:border-dark-700 dark:bg-dark-800">
            <p class="text-xs font-medium text-gray-500 dark:text-gray-400">{{ t('admin.reputation.statsTitle') }}</p>
            <div class="mt-1.5 flex flex-wrap gap-1.5">
              <span
                v-for="(tier, idx) in form.tiers"
                :key="tier.id || `stat-${idx}`"
                class="inline-flex items-center rounded-full bg-gray-100 px-2.5 py-0.5 text-xs font-medium text-gray-700 dark:bg-dark-700 dark:text-gray-200"
              >
                {{ tier.name || '-' }}: {{ tierAccountCount(tier.id) }}
              </span>
            </div>
          </div>
        </div>

        <!-- Basic Switch & Initial Score -->
        <div class="card space-y-5 p-6">
          <div class="flex items-start justify-between gap-4">
            <div>
              <h2 class="text-base font-semibold text-gray-900 dark:text-white">{{ t('admin.reputation.enableTitle') }}</h2>
              <p class="mt-1 text-sm text-gray-500 dark:text-gray-400">{{ t('admin.reputation.enableHint') }}</p>
            </div>
            <label class="relative inline-flex cursor-pointer items-center">
              <input v-model="form.enabled" type="checkbox" class="peer sr-only" />
              <div class="peer h-6 w-11 rounded-full bg-gray-200 after:absolute after:left-[2px] after:top-[2px] after:h-5 after:w-5 after:rounded-full after:border after:border-gray-300 after:bg-white after:transition-all after:content-[''] peer-checked:bg-primary-600 peer-checked:after:translate-x-full peer-checked:after:border-white dark:border-dark-600 dark:bg-dark-700"></div>
            </label>
          </div>

          <div class="max-w-xs border-t border-gray-100 pt-4 dark:border-dark-700">
            <label class="input-label">{{ t('admin.reputation.initialScore') }}</label>
            <input v-model.number="form.initial_score" type="number" min="0" max="100" step="1" class="input" />
            <p class="input-hint">{{ t('admin.reputation.initialScoreHint') }}</p>
          </div>
        </div>

        <!-- Tiers -->
        <div class="card space-y-4 p-6">
          <div class="flex flex-wrap items-center justify-between gap-2">
            <div>
              <h2 class="text-base font-semibold text-gray-900 dark:text-white">{{ t('admin.reputation.tiersTitle') }}</h2>
              <p class="mt-1 text-sm text-gray-500 dark:text-gray-400">{{ t('admin.reputation.tiersHint') }}</p>
            </div>
            <button type="button" class="btn btn-secondary btn-sm" @click="addTier">
              + {{ t('admin.reputation.addTier') }}
            </button>
          </div>

          <div class="overflow-x-auto">
            <table class="min-w-full divide-y divide-gray-200 text-sm dark:divide-dark-700">
              <thead>
                <tr class="text-left text-xs font-medium uppercase tracking-wider text-gray-500 dark:text-gray-400">
                  <th class="px-3 py-2">{{ t('admin.reputation.tierName') }}</th>
                  <th class="px-3 py-2">{{ t('admin.reputation.tierScore') }}</th>
                  <th class="px-3 py-2">{{ t('admin.reputation.tierAccountCount') }}</th>
                  <th class="px-3 py-2 text-right">{{ t('common.actions') }}</th>
                </tr>
              </thead>
              <tbody class="divide-y divide-gray-100 dark:divide-dark-700">
                <tr v-for="(tier, idx) in form.tiers" :key="tier.id || `new-${idx}`">
                  <td class="px-3 py-2">
                    <input
                      v-model="tier.name"
                      type="text"
                      class="input"
                      :placeholder="t('admin.reputation.tierNamePlaceholder')"
                    />
                  </td>
                  <td class="px-3 py-2">
                    <input v-model.number="tier.score" type="number" min="0" max="100" step="1" class="input w-32" />
                  </td>
                  <td class="px-3 py-2 text-gray-600 dark:text-gray-300">
                    {{ tierAccountCount(tier.id) }}
                  </td>
                  <td class="px-3 py-2 text-right">
                    <button
                      type="button"
                      class="btn btn-secondary btn-sm text-red-600 dark:text-red-400"
                      :disabled="tierAccountCount(tier.id) > 0"
                      :title="tierAccountCount(tier.id) > 0 ? t('admin.reputation.tierInUseTip', { count: tierAccountCount(tier.id) }) : undefined"
                      @click="removeTier(idx)"
                    >
                      {{ t('common.delete') }}
                    </button>
                  </td>
                </tr>
              </tbody>
            </table>
          </div>
        </div>

        <!-- Scoring Events -->
        <div class="card space-y-4 p-6">
          <div>
            <h2 class="text-base font-semibold text-gray-900 dark:text-white">{{ t('admin.reputation.eventsTitle') }}</h2>
            <p class="mt-1 text-sm text-gray-500 dark:text-gray-400">{{ t('admin.reputation.eventsHint') }}</p>
          </div>

          <div class="divide-y divide-gray-100 dark:divide-dark-700">
            <div v-for="item in eventDefinitions" :key="item.key" class="flex flex-col gap-3 py-4 lg:flex-row lg:items-center lg:justify-between">
              <div class="min-w-0 flex-1">
                <div class="flex items-center gap-3">
                  <label class="inline-flex cursor-pointer items-center gap-2">
                    <input
                      v-model="form.events[item.key].enabled"
                      type="checkbox"
                      class="rounded border-gray-300 text-primary-600 focus:ring-primary-500"
                    />
                    <span class="font-medium text-gray-900 dark:text-white">{{ t(item.titleKey) }}</span>
                  </label>
                </div>
                <p class="mt-1 text-xs text-gray-500 dark:text-gray-400">{{ t(item.descKey) }}</p>
              </div>

              <div v-if="item.kind === 'deduct'" class="flex items-center gap-2">
                <span class="text-xs text-gray-500 dark:text-gray-400">{{ t('admin.reputation.deductPoints') }}</span>
                <input
                  v-model.number="form.events[item.key].delta"
                  type="number"
                  min="0"
                  max="100"
                  step="1"
                  class="input w-24"
                  :disabled="!form.events[item.key].enabled"
                />
              </div>

              <div v-else-if="item.kind === 'amount'" class="flex flex-wrap items-center gap-2">
                <span class="text-xs text-gray-500 dark:text-gray-400">{{ t('admin.reputation.thresholdAmount') }}</span>
                <input
                  v-model.number="form.events[item.key].threshold_amount"
                  type="number"
                  min="0.01"
                  step="any"
                  class="input w-28"
                  :disabled="!form.events[item.key].enabled"
                />
                <span class="text-xs text-gray-500 dark:text-gray-400">{{ t('admin.reputation.pointsPerThreshold') }}</span>
                <input
                  v-model.number="form.events[item.key].points_per_threshold"
                  type="number"
                  min="0"
                  max="100"
                  step="1"
                  class="input w-24"
                  :disabled="!form.events[item.key].enabled"
                />
              </div>
            </div>
          </div>
        </div>

        <!-- Score Change Ledger -->
        <div class="card space-y-4 p-6">
          <div class="flex flex-col gap-3 lg:flex-row lg:items-center lg:justify-between">
            <div>
              <h2 class="text-base font-semibold text-gray-900 dark:text-white">{{ t('admin.reputation.logsTitle') }}</h2>
              <p class="mt-1 text-sm text-gray-500 dark:text-gray-400">{{ t('admin.reputation.logsHint') }}</p>
            </div>
            <div class="flex flex-wrap items-center gap-2">
              <input
                v-model="logSearch"
                type="text"
                class="input w-56"
                :placeholder="t('admin.reputation.searchPlaceholder')"
                @keyup.enter="loadLogs(1)"
              />
              <select v-model="logEvent" class="input w-44" @change="loadLogs(1)">
                <option value="">{{ t('admin.reputation.allEvents') }}</option>
                <option v-for="opt in logEventOptions" :key="opt.value" :value="opt.value">{{ t(opt.labelKey) }}</option>
              </select>
              <button type="button" class="btn btn-secondary" :disabled="logsLoading" @click="loadLogs(logPage)">
                {{ t('admin.reputation.refreshLogs') }}
              </button>
            </div>
          </div>

          <div class="overflow-x-auto">
            <table class="min-w-full divide-y divide-gray-200 text-sm dark:divide-dark-700">
              <thead>
                <tr class="text-left text-xs font-medium uppercase tracking-wider text-gray-500 dark:text-gray-400">
                  <th class="px-3 py-2">{{ t('admin.reputation.colTime') }}</th>
                  <th class="px-3 py-2">{{ t('admin.reputation.colUser') }}</th>
                  <th class="px-3 py-2">{{ t('admin.reputation.colEvent') }}</th>
                  <th class="px-3 py-2">{{ t('admin.reputation.colDelta') }}</th>
                  <th class="px-3 py-2">{{ t('admin.reputation.colScoreRange') }}</th>
                  <th class="px-3 py-2">{{ t('admin.reputation.colContext') }}</th>
                  <th class="px-3 py-2">{{ t('admin.reputation.colReason') }}</th>
                </tr>
              </thead>
              <tbody class="divide-y divide-gray-100 dark:divide-dark-700">
                <tr v-if="!logsLoading && logs.length === 0">
                  <td colspan="7" class="px-3 py-8 text-center text-gray-400">
                    {{ t('admin.reputation.noLogs') }}
                  </td>
                </tr>
                <tr v-for="row in logs" :key="row.id">
                  <td class="whitespace-nowrap px-3 py-2 text-xs text-gray-500 dark:text-gray-400">
                    {{ formatDateTime(row.created_at) }}
                  </td>
                  <td class="px-3 py-2">
                    <div class="font-medium text-gray-900 dark:text-white">{{ row.user_email || `#${row.user_id}` }}</div>
                    <div class="text-xs text-gray-400">ID: {{ row.user_id }}</div>
                  </td>
                  <td class="whitespace-nowrap px-3 py-2">
                    <span class="inline-flex items-center rounded-full bg-gray-100 px-2.5 py-0.5 text-xs font-medium text-gray-700 dark:bg-dark-700 dark:text-gray-200">
                      {{ eventLabel(row.event) }}
                    </span>
                  </td>
                  <td class="whitespace-nowrap px-3 py-2 font-semibold">
                    <span :class="row.delta > 0 ? 'text-emerald-600 dark:text-emerald-400' : row.delta < 0 ? 'text-red-600 dark:text-red-400' : 'text-gray-500'">
                      {{ row.delta > 0 ? `+${row.delta}` : row.delta }}
                    </span>
                  </td>
                  <td class="whitespace-nowrap px-3 py-2 text-gray-700 dark:text-gray-300">
                    {{ row.score_before }} → {{ row.score_after }}
                  </td>
                  <td class="px-3 py-2 text-xs text-gray-600 dark:text-gray-300">
                    <div v-if="row.account_id">{{ row.account_name || `Account #${row.account_id}` }}</div>
                    <div v-if="row.amount != null">{{ Number(row.amount).toFixed(2) }}</div>
                    <div v-if="row.actor_admin_email">Admin: {{ row.actor_admin_email }}</div>
                    <div v-if="row.request_id" class="truncate max-w-[180px] text-gray-400" :title="row.request_id">{{ row.request_id }}</div>
                  </td>
                  <td class="max-w-xs truncate px-3 py-2 text-xs text-gray-600 dark:text-gray-300" :title="row.reason || undefined">
                    {{ row.reason || '-' }}
                  </td>
                </tr>
              </tbody>
            </table>
          </div>

          <div v-if="logPages > 1" class="flex items-center justify-between border-t border-gray-100 pt-3 text-xs text-gray-500 dark:border-dark-700">
            <span>{{ logPage }} / {{ logPages }} ({{ logTotal }})</span>
            <div class="flex items-center gap-2">
              <button type="button" class="btn btn-secondary btn-sm" :disabled="logPage <= 1 || logsLoading" @click="loadLogs(logPage - 1)">
                {{ t('admin.reputation.prevPage') }}
              </button>
              <button type="button" class="btn btn-secondary btn-sm" :disabled="logPage >= logPages || logsLoading" @click="loadLogs(logPage + 1)">
                {{ t('admin.reputation.nextPage') }}
              </button>
            </div>
          </div>
        </div>
      </template>
    </div>
  </AppLayout>
</template>

<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import AppLayout from '@/components/layout/AppLayout.vue'
import { useAppStore } from '@/stores/app'
import {
  reputationAPI,
  type ReputationAccountStats,
  type ReputationEventRule,
  type ReputationScoreLog,
  type ReputationSettings,
  type ReputationTier
} from '@/api/admin/reputation'
import { useReputationSettings } from '@/composables/useReputationSettings'

const { t } = useI18n()
const appStore = useAppStore()
const { setSettings } = useReputationSettings()

const loading = ref(true)
const saving = ref(false)
const stats = ref<ReputationAccountStats | null>(null)

const defaultEvents = (): Record<string, ReputationEventRule> => ({
  register: { enabled: true, delta: 60 },
  content_audit_block: { enabled: true, delta: 5 },
  own_account_security: { enabled: true, delta: 20 },
  upstream_security: { enabled: true, delta: 5 },
  upstream_safety_refusal: { enabled: true, delta: 5 },
  recharge: { enabled: true, delta: 0, threshold_amount: 100, points_per_threshold: 5 },
  redeem_balance: { enabled: true, delta: 0, threshold_amount: 100, points_per_threshold: 5 }
})

const form = reactive<{
  enabled: boolean
  initial_score: number
  tiers: ReputationTier[]
  events: Record<string, ReputationEventRule>
}>({
  enabled: false,
  initial_score: 60,
  tiers: [],
  events: defaultEvents()
})

const eventDefinitions = [
  { key: 'register', kind: 'register', titleKey: 'admin.reputation.eventRegister', descKey: 'admin.reputation.eventRegisterDesc' },
  { key: 'content_audit_block', kind: 'deduct', titleKey: 'admin.reputation.eventContentAudit', descKey: 'admin.reputation.eventContentAuditDesc' },
  { key: 'own_account_security', kind: 'deduct', titleKey: 'admin.reputation.eventOwnAccountSecurity', descKey: 'admin.reputation.eventOwnAccountSecurityDesc' },
  { key: 'upstream_security', kind: 'deduct', titleKey: 'admin.reputation.eventUpstreamSecurity', descKey: 'admin.reputation.eventUpstreamSecurityDesc' },
  { key: 'upstream_safety_refusal', kind: 'deduct', titleKey: 'admin.reputation.eventUpstreamSafetyRefusal', descKey: 'admin.reputation.eventUpstreamSafetyRefusalDesc' },
  { key: 'recharge', kind: 'amount', titleKey: 'admin.reputation.eventRecharge', descKey: 'admin.reputation.eventRechargeDesc' },
  { key: 'redeem_balance', kind: 'amount', titleKey: 'admin.reputation.eventRedeemBalance', descKey: 'admin.reputation.eventRedeemBalanceDesc' }
] as const

const logEventOptions = [
  { value: 'register', labelKey: 'admin.reputation.eventRegister' },
  { value: 'content_audit_block', labelKey: 'admin.reputation.eventContentAudit' },
  { value: 'own_account_security', labelKey: 'admin.reputation.eventOwnAccountSecurity' },
  { value: 'upstream_security', labelKey: 'admin.reputation.eventUpstreamSecurity' },
  { value: 'upstream_safety_refusal', labelKey: 'admin.reputation.eventUpstreamSafetyRefusal' },
  { value: 'recharge', labelKey: 'admin.reputation.eventRecharge' },
  { value: 'redeem_balance', labelKey: 'admin.reputation.eventRedeemBalance' },
  { value: 'admin_adjust', labelKey: 'admin.reputation.eventAdminAdjust' }
] as const

const logs = ref<ReputationScoreLog[]>([])
const logsLoading = ref(false)
const logSearch = ref('')
const logEvent = ref('')
const logPage = ref(1)
const logPages = ref(1)
const logTotal = ref(0)

const applySettings = (data: ReputationSettings) => {
  form.enabled = Boolean(data.enabled)
  form.initial_score = Number(data.initial_score ?? 60)
  form.tiers = (data.tiers || []).map((tier) => ({ ...tier }))
  const merged = defaultEvents()
  for (const key of Object.keys(merged)) {
    if (data.events && data.events[key]) {
      merged[key] = { ...merged[key], ...data.events[key] }
    }
  }
  form.events = merged
  stats.value = data.stats ?? null
  setSettings(data)
}

const tierAccountCount = (tierId: string): number => {
  if (!tierId || !stats.value?.tier_counts) return 0
  return stats.value.tier_counts[tierId] || 0
}

const addTier = () => {
  form.tiers.push({ id: '', name: '', score: 0 })
}

const removeTier = (idx: number) => {
  form.tiers.splice(idx, 1)
}

const eventLabel = (event: string): string => {
  const found = logEventOptions.find((item) => item.value === event)
  return found ? t(found.labelKey) : event
}

const formatDateTime = (raw: string): string => {
  if (!raw) return '-'
  const d = new Date(raw)
  return Number.isNaN(d.getTime()) ? raw : d.toLocaleString()
}

const loadSettings = async () => {
  loading.value = true
  try {
    const data = await reputationAPI.getSettings()
    applySettings(data)
  } catch (err: any) {
    appStore.showError(err?.message || t('admin.reputation.loadFailed'))
  } finally {
    loading.value = false
  }
}

const loadLogs = async (page = 1) => {
  logsLoading.value = true
  try {
    const res = await reputationAPI.listLogs({
      page,
      page_size: 20,
      search: logSearch.value.trim() || undefined,
      event: logEvent.value || undefined
    })
    logs.value = res.items || []
    logPage.value = res.page || page
    logPages.value = res.pages || 1
    logTotal.value = res.total || 0
  } catch (err: any) {
    appStore.showError(err?.message || t('admin.reputation.loadFailed'))
  } finally {
    logsLoading.value = false
  }
}

const isValidScore = (v: unknown): v is number =>
  typeof v === 'number' && Number.isInteger(v) && v >= 0 && v <= 100

const handleSave = async () => {
  if (!isValidScore(form.initial_score)) {
    appStore.showError(t('admin.reputation.invalidScoreInput'))
    return
  }
  for (const tier of form.tiers) {
    if (!isValidScore(tier.score)) {
      appStore.showError(t('admin.reputation.invalidScoreInput'))
      return
    }
  }
  const normalizedEvents: Record<string, ReputationEventRule> = {}
  for (const def of eventDefinitions) {
    const rule = form.events[def.key]
    if (def.kind === 'register') {
      normalizedEvents[def.key] = { enabled: Boolean(rule.enabled), delta: form.initial_score }
    } else if (def.kind === 'deduct') {
      if (typeof rule.delta !== 'number' || !Number.isInteger(rule.delta) || rule.delta < 0 || rule.delta > 100) {
        appStore.showError(t('admin.reputation.invalidEventNumber'))
        return
      }
      normalizedEvents[def.key] = { enabled: Boolean(rule.enabled), delta: rule.delta }
    } else {
      const th = rule.threshold_amount
      const pts = rule.points_per_threshold
      if (rule.enabled) {
        if (typeof th !== 'number' || !Number.isFinite(th) || th <= 0) {
          appStore.showError(t('admin.reputation.invalidEventNumber'))
          return
        }
        if (typeof pts !== 'number' || !Number.isInteger(pts) || pts < 0 || pts > 100) {
          appStore.showError(t('admin.reputation.invalidEventNumber'))
          return
        }
      }
      normalizedEvents[def.key] = {
        enabled: Boolean(rule.enabled),
        delta: 0,
        threshold_amount: typeof th === 'number' && Number.isFinite(th) ? th : 0,
        points_per_threshold: typeof pts === 'number' && Number.isInteger(pts) ? pts : 0
      }
    }
  }

  saving.value = true
  try {
    const updated = await reputationAPI.updateSettings({
      enabled: form.enabled,
      initial_score: form.initial_score,
      tiers: form.tiers.map((tier) => ({
        id: tier.id,
        name: tier.name.trim(),
        score: tier.score
      })),
      events: normalizedEvents
    })
    applySettings(updated)
    appStore.showSuccess(t('admin.reputation.saved'))
  } catch (err: any) {
    appStore.showError(err?.message || t('admin.reputation.saveFailed'))
  } finally {
    saving.value = false
  }
}

onMounted(() => {
  void loadSettings()
  void loadLogs(1)
})
</script>
