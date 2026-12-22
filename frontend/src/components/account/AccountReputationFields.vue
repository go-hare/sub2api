<template>
  <div v-if="visible" class="space-y-4 rounded-xl border border-gray-200 bg-gray-50/70 p-4 dark:border-dark-600 dark:bg-dark-800/60">
    <div class="flex items-center justify-between">
      <h4 class="text-sm font-semibold text-gray-900 dark:text-white">
        {{ t('admin.reputation.accountFieldTitle') }}
      </h4>
    </div>

    <!-- Single-account mode (Create / Edit) -->
    <template v-if="mode === 'single'">
      <div>
        <label class="input-label">{{ t('admin.reputation.accountTierLabel') }}</label>
        <Select
          :model-value="tierId"
          :options="tierOptions"
          :placeholder="t('admin.reputation.accountTierPlaceholder')"
          :searchable="false"
          @update:model-value="$emit('update:tierId', String($event ?? ''))"
        />
        <p class="input-hint">{{ t('admin.reputation.accountTierHint') }}</p>
      </div>

      <div>
        <label class="input-label">{{ t('admin.reputation.accountScoreEnabledLabel') }}</label>
        <Select
          :model-value="scoreSelectValue"
          :options="singleScoreOptions"
          :searchable="false"
          @update:model-value="onSingleScoreChange(String($event ?? 'default'))"
        />
        <p class="input-hint">{{ t('admin.reputation.accountScoreEnabledHint') }}</p>
      </div>
    </template>

    <!-- Bulk-edit mode -->
    <template v-else>
      <div class="space-y-3">
        <div>
          <div class="mb-2 flex items-center justify-between">
            <label class="input-label mb-0" for="bulk-reputation-tier-enabled">
              {{ t('admin.reputation.bulkEnableTier') }}
            </label>
            <input
              id="bulk-reputation-tier-enabled"
              :checked="enableTier"
              type="checkbox"
              class="rounded border-gray-300 text-primary-600 focus:ring-primary-500"
              @change="$emit('update:enableTier', ($event.target as HTMLInputElement).checked)"
            />
          </div>
          <div :class="!enableTier && 'pointer-events-none opacity-50'">
            <Select
              :model-value="tierId"
              :options="tierOptions"
              :placeholder="t('admin.reputation.accountTierPlaceholder')"
              :searchable="false"
              @update:model-value="$emit('update:tierId', String($event ?? ''))"
            />
          </div>
        </div>

        <div class="border-t border-gray-200 pt-3 dark:border-dark-600">
          <div class="mb-2 flex items-center justify-between">
            <label class="input-label mb-0" for="bulk-reputation-score-enabled">
              {{ t('admin.reputation.bulkEnableScore') }}
            </label>
            <input
              id="bulk-reputation-score-enabled"
              :checked="enableScore"
              type="checkbox"
              class="rounded border-gray-300 text-primary-600 focus:ring-primary-500"
              @change="$emit('update:enableScore', ($event.target as HTMLInputElement).checked)"
            />
          </div>
          <div :class="!enableScore && 'pointer-events-none opacity-50'">
            <Select
              :model-value="scoreSelectValue"
              :options="bulkScoreOptions"
              :searchable="false"
              @update:model-value="onSingleScoreChange(String($event ?? 'default'))"
            />
          </div>
        </div>
      </div>
    </template>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import Select from '@/components/common/Select.vue'
import {
  defaultReputationScoreEnabledForType,
  useReputationSettings
} from '@/composables/useReputationSettings'

const props = withDefaults(
  defineProps<{
    mode?: 'single' | 'bulk'
    accountType?: string
    tierId: string
    scoreEnabled: boolean | null
    enableTier?: boolean
    enableScore?: boolean
    showWhenDisabled?: boolean
  }>(),
  {
    mode: 'single',
    accountType: '',
    enableTier: false,
    enableScore: false,
    showWhenDisabled: false
  }
)

const emit = defineEmits<{
  (e: 'update:tierId', value: string): void
  (e: 'update:scoreEnabled', value: boolean | null): void
  (e: 'update:enableTier', value: boolean): void
  (e: 'update:enableScore', value: boolean): void
}>()

const { t } = useI18n()
const { enabled, tiers, load } = useReputationSettings()

onMounted(() => {
  void load()
})

const visible = computed(() => {
  if (props.mode === 'bulk') {
    return (enabled.value || props.showWhenDisabled) && tiers.value.length > 0
  }
  return enabled.value && tiers.value.length > 0
})

const tierOptions = computed(() =>
  tiers.value.map((tier) => ({
    value: tier.id,
    label: `${tier.name} (≥ ${tier.score})`
  }))
)

const defaultStateLabel = computed(() =>
  defaultReputationScoreEnabledForType(props.accountType)
    ? t('admin.reputation.accountScoreStateOn')
    : t('admin.reputation.accountScoreStateOff')
)

const singleScoreOptions = computed(() => [
  {
    value: 'default',
    label: t('admin.reputation.accountScoreDefault', { state: defaultStateLabel.value })
  },
  { value: 'on', label: t('admin.reputation.accountScoreOn') },
  { value: 'off', label: t('admin.reputation.accountScoreOff') }
])

const bulkScoreOptions = computed(() => [
  { value: 'default', label: t('admin.reputation.bulkScoreFollowDefault') },
  { value: 'on', label: t('admin.reputation.accountScoreOn') },
  { value: 'off', label: t('admin.reputation.accountScoreOff') }
])

const scoreSelectValue = computed(() => {
  if (props.scoreEnabled === true) return 'on'
  if (props.scoreEnabled === false) return 'off'
  return 'default'
})

const onSingleScoreChange = (val: string) => {
  if (val === 'on') emit('update:scoreEnabled', true)
  else if (val === 'off') emit('update:scoreEnabled', false)
  else emit('update:scoreEnabled', null)
}
</script>
