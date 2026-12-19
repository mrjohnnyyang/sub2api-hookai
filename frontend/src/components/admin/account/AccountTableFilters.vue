<template>
  <div class="grid min-w-0 w-full grid-cols-2 items-center gap-2 sm:flex sm:flex-wrap">
    <SearchInput
      :model-value="searchQuery"
      :placeholder="t('admin.accounts.searchAccounts')"
      class="col-span-2 min-w-0 w-full sm:w-56"
      @update:model-value="$emit('update:searchQuery', $event)"
      @search="$emit('change')"
    />
    <Select :model-value="filters.platform" :aria-label="t('admin.accounts.allPlatforms')" class="min-w-0 w-full sm:w-36" :options="pOpts" @update:model-value="updatePlatform" @change="$emit('change')" />
    <Select :model-value="filters.status" :aria-label="t('admin.accounts.allStatus')" class="min-w-0 w-full sm:w-36" :options="sOpts" @update:model-value="updateStatus" @change="$emit('change')" />
    <Select :model-value="filters.type" :aria-label="t('admin.accounts.allTypes')" class="min-w-0 w-full sm:w-36" :options="tOpts" @update:model-value="updateType" @change="$emit('change')" />
    <Select :model-value="filters.plan_type" aria-label="全部套餐" class="min-w-0 w-full sm:w-36" :options="planOpts" @update:model-value="updatePlanType" @change="$emit('change')" />
    <Select :model-value="filters.usage_window" aria-label="全部用量窗口" class="min-w-0 w-full sm:w-40" :options="usageWindowOpts" @update:model-value="updateUsageWindow" @change="$emit('change')" />
    <Select :model-value="filters.privacy_mode" :aria-label="t('admin.accounts.allPrivacyModes')" class="min-w-0 w-full sm:w-44" :options="privacyOpts" @update:model-value="updatePrivacyMode" @change="$emit('change')" />
    <Select :model-value="filters.group" :aria-label="t('admin.accounts.allGroups')" class="min-w-0 w-full sm:w-36" :options="gOpts" @update:model-value="updateGroup" @change="$emit('change')" />
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'; import { useI18n } from 'vue-i18n'; import Select from '@/components/common/Select.vue'; import SearchInput from '@/components/common/SearchInput.vue'
import type { AdminGroup } from '@/types'
import { CONCRETE_PLATFORM_OPTIONS } from '@/constants/platforms'
const props = defineProps<{ searchQuery: string; filters: Record<string, any>; groups?: AdminGroup[] }>()
const emit = defineEmits(['update:searchQuery', 'update:filters', 'change']); const { t } = useI18n()
const matchesAccountPlatform = (group: AdminGroup, platform: unknown) =>
  platform === 'gateway' ? !group.require_oauth_only : group.platform === platform
const updatePlatform = (value: string | number | boolean | null) => {
  const group = props.filters.group
  const groupMatchesPlatform = !value || !group || group === 'ungrouped' ||
    (props.groups || []).some(g => String(g.id) === String(group) && matchesAccountPlatform(g, value))
  emit('update:filters', { ...props.filters, platform: value, group: groupMatchesPlatform ? group : '' })
}
const updateType = (value: string | number | boolean | null) => { emit('update:filters', { ...props.filters, type: value }) }
const updatePlanType = (value: string | number | boolean | null) => { emit('update:filters', { ...props.filters, plan_type: value }) }
const updateUsageWindow = (value: string | number | boolean | null) => { emit('update:filters', { ...props.filters, usage_window: value }) }
const updateStatus = (value: string | number | boolean | null) => { emit('update:filters', { ...props.filters, status: value }) }
const updatePrivacyMode = (value: string | number | boolean | null) => { emit('update:filters', { ...props.filters, privacy_mode: value }) }
const updateGroup = (value: string | number | boolean | null) => { emit('update:filters', { ...props.filters, group: value }) }
const pOpts = computed(() => [{ value: '', label: t('admin.accounts.allPlatforms') }, ...CONCRETE_PLATFORM_OPTIONS, { value: 'gateway', label: 'Sub2API / New API' }])
const tOpts = computed(() => [{ value: '', label: t('admin.accounts.allTypes') }, { value: 'oauth', label: t('admin.accounts.oauthType') }, { value: 'setup-token', label: t('admin.accounts.setupToken') }, { value: 'apikey', label: t('admin.accounts.apiKey') }, { value: 'bedrock', label: 'AWS Bedrock' }, { value: 'gateway', label: 'Sub2API / New API' }])
const planOpts = computed(() => [
  { value: '', label: '全部套餐' },
  { value: 'pro_500', label: 'Pro 500' },
  { value: 'pro_200', label: 'Pro 200' },
  { value: 'pro_100', label: 'Pro 100' },
  { value: 'business', label: 'Business' },
  { value: 'team', label: 'Team' },
  { value: 'plus', label: 'Plus' },
  { value: 'go', label: 'Go' },
  { value: 'edu', label: 'Edu' },
  { value: 'enterprise', label: 'Enterprise' },
  { value: 'free', label: 'Free' }
])
const usageWindowOpts = computed(() => [
  { value: '', label: '全部用量窗口' },
  { value: '5h_full', label: '5h 已满' },
  { value: '7d_full', label: '7d 已满' },
  { value: 'any_full', label: '任一已满' },
  { value: '5h_available', label: '5h 可用' },
  { value: '7d_available', label: '7d 可用' },
  { value: 'any_available', label: '任一可用' }
])
const sOpts = computed(() => [{ value: '', label: t('admin.accounts.allStatus') }, { value: 'active', label: t('admin.accounts.status.active') }, { value: 'inactive', label: t('admin.accounts.status.inactive') }, { value: 'error', label: t('admin.accounts.status.error') }, { value: 'rate_limited', label: t('admin.accounts.status.rateLimited') }, { value: 'temp_unschedulable', label: t('admin.accounts.status.tempUnschedulable') }, { value: 'unschedulable', label: t('admin.accounts.status.unschedulable') }])
const privacyOpts = computed(() => [
  { value: '', label: t('admin.accounts.allPrivacyModes') },
  { value: '__unset__', label: t('admin.accounts.privacyUnset') },
  { value: 'training_off', label: 'Privacy' },
  { value: 'training_set_cf_blocked', label: 'CF' },
  { value: 'training_set_failed', label: 'Fail' }
])
const gOpts = computed(() => [
  { value: '', label: t('admin.accounts.allGroups') },
  { value: 'ungrouped', label: t('admin.accounts.ungroupedGroup') },
  ...(props.groups || [])
    .filter(g => !props.filters.platform || matchesAccountPlatform(g, props.filters.platform))
    .map(g => ({ value: String(g.id), label: g.name }))
])
</script>
