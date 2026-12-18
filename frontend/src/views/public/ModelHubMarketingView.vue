<template>
  <div class="min-h-screen bg-gray-50 text-gray-950 dark:bg-dark-950 dark:text-white">
    <LandingNav />

    <main class="px-4 py-10 sm:px-6 lg:px-8">
      <div class="mx-auto max-w-[1600px]">
        <section class="space-y-3">
          <div class="flex flex-col gap-5 lg:flex-row lg:items-end lg:justify-between">
            <div>
              <p class="text-sm font-extrabold uppercase tracking-[0.22em] text-primary-600 dark:text-primary-300">
                {{ t('modelHub.eyebrow') }}
              </p>
              <h1 class="mt-3 text-3xl font-black tracking-normal text-gray-950 dark:text-white sm:text-4xl">
                {{ t('modelHub.title') }}
                <span class="ml-2 align-middle text-lg font-semibold text-gray-400 dark:text-dark-400">
                  {{ t('modelHub.totalCount', { count: modelRows.length }) }}
                </span>
              </h1>
              <p class="mt-3 max-w-3xl text-base font-medium leading-7 text-gray-600 dark:text-dark-300">
                {{ t('modelHub.description') }}
              </p>
            </div>

            <RouterLink
              to="/register"
              class="inline-flex items-center justify-center rounded-xl bg-primary-600 px-5 py-3 text-sm font-extrabold text-white shadow-lg shadow-primary-500/20 transition-colors hover:bg-primary-700"
            >
              {{ t('home.hero.primaryAction') }}
            </RouterLink>
          </div>
        </section>

        <section class="mt-8 space-y-6">
          <div class="flex flex-col gap-3 lg:flex-row lg:items-center">
            <div class="relative flex-1">
              <Icon
                name="search"
                size="md"
                class="pointer-events-none absolute left-4 top-1/2 -translate-y-1/2 text-gray-400 dark:text-dark-400"
              />
              <input
                v-model="searchQuery"
                type="search"
                :placeholder="t('modelHub.searchPlaceholder')"
                class="h-12 w-full rounded-xl border border-gray-200 bg-white px-12 text-sm font-medium text-gray-900 shadow-sm outline-none transition focus:border-primary-400 focus:ring-4 focus:ring-primary-500/10 dark:border-dark-800 dark:bg-dark-900 dark:text-white"
              />
            </div>

            <div class="flex flex-wrap items-center gap-2">
              <button
                type="button"
                class="inline-flex h-12 items-center gap-2 rounded-xl border border-gray-200 bg-white px-4 text-sm font-bold text-gray-800 shadow-sm transition hover:border-primary-200 hover:text-primary-700 dark:border-dark-800 dark:bg-dark-900 dark:text-dark-100 dark:hover:text-primary-300"
                @click="toggleCurrency"
              >
                <Icon name="swap" size="sm" class="text-primary-600 dark:text-primary-300" />
                <span>{{ currency === 'USD' ? '$ USD' : '¥ CNY' }}</span>
                <span v-if="currency === 'CNY'" class="text-xs font-medium text-gray-400">1:1</span>
              </button>

              <div class="hidden h-12 items-center rounded-xl border border-gray-200 bg-white p-1 shadow-sm dark:border-dark-800 dark:bg-dark-900 md:flex">
                <button
                  type="button"
                  :class="viewModeButtonClass('list')"
                  @click="viewMode = 'list'"
                >
                  <Icon name="document" size="xs" />
                  {{ t('modelHub.viewList') }}
                </button>
                <button
                  type="button"
                  :class="viewModeButtonClass('grid')"
                  @click="viewMode = 'grid'"
                >
                  <Icon name="grid" size="xs" />
                  {{ t('modelHub.viewGrid') }}
                </button>
              </div>
            </div>
          </div>

          <div class="grid gap-6 xl:grid-cols-[220px_minmax(0,1fr)]">
            <aside class="space-y-4">
              <FilterPanel
                :title="t('modelHub.filterProvider')"
                :items="providerFilterItems"
                :active="providerFilter"
                @select="providerFilter = $event"
              />
              <FilterPanel
                :title="t('modelHub.filterCapability')"
                :items="capabilityFilterItems"
                :active="capabilityFilter"
                @select="capabilityFilter = $event"
              />
              <FilterPanel
                v-if="groupFilterItems.length > 1"
                :title="t('modelHub.filterGroup')"
                :items="groupFilterItems"
                :active="groupFilter"
                @select="groupFilter = $event"
              />
            </aside>

            <section class="min-w-0">
              <div v-if="loading" class="rounded-2xl border border-gray-200 bg-white py-20 text-center shadow-sm dark:border-dark-800 dark:bg-dark-900">
                <Icon name="refresh" size="lg" class="mx-auto animate-spin text-gray-400" />
                <p class="mt-3 text-sm font-semibold text-gray-500 dark:text-dark-300">{{ t('common.loading') }}</p>
              </div>

              <div v-else-if="filteredRows.length === 0" class="rounded-2xl border border-gray-200 bg-white py-20 text-center shadow-sm dark:border-dark-800 dark:bg-dark-900">
                <Icon name="inbox" size="xl" class="mx-auto text-gray-400" />
                <p class="mt-3 text-sm font-semibold text-gray-500 dark:text-dark-300">{{ t('modelHub.noModels') }}</p>
              </div>

              <div v-else-if="viewMode === 'list'" class="hidden overflow-hidden rounded-2xl border border-gray-200 bg-white shadow-sm dark:border-dark-800 dark:bg-dark-900 md:block">
                <div class="grid grid-cols-[minmax(260px,2fr)_minmax(140px,1fr)_110px_110px_90px_130px_32px] items-center gap-3 border-b border-gray-100 bg-gray-50/70 px-5 py-3 text-[11px] font-extrabold uppercase tracking-[0.08em] text-gray-500 dark:border-dark-800 dark:bg-dark-800/60 dark:text-dark-300">
                  <div>{{ t('modelHub.colModel') }}</div>
                  <div>{{ t('modelHub.colCapability') }}</div>
                  <div class="text-right">{{ t('modelHub.input') }}</div>
                  <div class="text-right">{{ t('modelHub.output') }}</div>
                  <div class="text-right">{{ t('modelHub.context') }}</div>
                  <div class="text-right">{{ t('modelHub.colGroups') }}</div>
                  <div />
                </div>

                <ModelListRow
                  v-for="(row, index) in filteredRows"
                  :key="row.id"
                  :row="row"
                  :index="index"
                  :currency="currency"
                  :expanded="expandedRows[row.id] === true"
                  @toggle="toggleRow(row.id)"
                  @copy="copyModel(row.id)"
                />
              </div>

              <div v-else class="grid gap-5 md:grid-cols-2 2xl:grid-cols-3">
                <ModelCard
                  v-for="(row, index) in filteredRows"
                  :key="row.id"
                  :row="row"
                  :index="index"
                  :currency="currency"
                  :expanded="expandedRows[row.id] === true"
                  @toggle="toggleRow(row.id)"
                  @copy="copyModel(row.id)"
                />
              </div>

              <div v-if="viewMode === 'list'" class="grid gap-5 md:hidden">
                <ModelCard
                  v-for="(row, index) in filteredRows"
                  :key="row.id"
                  :row="row"
                  :index="index"
                  :currency="currency"
                  :expanded="expandedRows[row.id] === true"
                  @toggle="toggleRow(row.id)"
                  @copy="copyModel(row.id)"
                />
              </div>
            </section>
          </div>
        </section>
      </div>
    </main>

    <LandingFooter />
  </div>
</template>

<script setup lang="ts">
import { computed, defineComponent, h, onMounted, ref, type PropType } from 'vue'
import { RouterLink } from 'vue-router'
import { useI18n } from 'vue-i18n'
import LandingNav from '@/components/public/LandingNav.vue'
import LandingFooter from '@/components/public/LandingFooter.vue'
import Icon from '@/components/icons/Icon.vue'
import PlatformIcon from '@/components/common/PlatformIcon.vue'
import userChannelsAPI, {
  type UserAvailableChannel,
  type UserAvailableGroup,
  type UserSupportedModel,
  type UserSupportedModelPricing
} from '@/api/channels'
import { BILLING_MODE_IMAGE, BILLING_MODE_PER_REQUEST } from '@/constants/channel'
import type { BillingMode } from '@/constants/channel'
import type { GroupPlatform } from '@/types'
import { useAppStore } from '@/stores/app'
import { extractApiErrorMessage } from '@/utils/apiError'
import { platformBadgeClass, platformLabel, platformTextClass } from '@/utils/platformColors'

type Currency = 'USD' | 'CNY'
type ViewMode = 'list' | 'grid'
type FilterItem = { value: string; label: string; count: number; tone?: string }

interface ModelGroupPrice {
  key: string
  id: number
  name: string
  channelName: string
  channelDescription: string
  platform: string
  multiplier: number
  isExclusive: boolean
  inputPrice: number | null
  outputPrice: number | null
  cacheReadPrice: number | null
  cacheWritePrice: number | null
  perRequestPrice: number | null
}

interface ModelRow {
  id: string
  provider: string
  channelName: string
  channelDescription: string
  capabilities: string[]
  features: string[]
  contextWindow: number | null
  pricing: UserSupportedModelPricing | null
  groups: ModelGroupPrice[]
  cheapestGroup: ModelGroupPrice | null
}

const CNY_RATE = 1
const TOKENS_PER_MILLION = 1_000_000
const MAINSTREAM_MODEL_ORDER = [
  'gpt-5.5',
  'gpt-5.4',
  'gpt-image-2',
  'codex-auto-review',
  'gpt-4.1-mini',
  'gpt-4o-mini'
]
const MAINSTREAM_MODEL_RANK = new Map(MAINSTREAM_MODEL_ORDER.map((name, index) => [name, index]))

const { t } = useI18n()
const appStore = useAppStore()

const channels = ref<UserAvailableChannel[]>([])
const loading = ref(false)
const searchQuery = ref('')
const providerFilter = ref('all')
const capabilityFilter = ref('all')
const groupFilter = ref('all')
const currency = ref<Currency>('USD')
const viewMode = ref<ViewMode>('list')
const expandedRows = ref<Record<string, boolean>>({})

const modelRows = computed<ModelRow[]>(() => buildModelRows(channels.value))

const filteredRows = computed(() => {
  const q = searchQuery.value.trim().toLowerCase()
  return modelRows.value.filter((row) => {
    if (q) {
      const haystack = [
        row.id,
        row.provider,
        row.channelName,
        row.channelDescription,
        ...row.capabilities,
        ...row.features,
        ...row.groups.map((g) => g.name)
      ].join(' ').toLowerCase()
      if (!haystack.includes(q)) return false
    }
    if (providerFilter.value !== 'all' && row.provider !== providerFilter.value) return false
    if (capabilityFilter.value !== 'all' && !row.capabilities.includes(capabilityFilter.value)) return false
    if (groupFilter.value !== 'all' && !row.groups.some((g) => String(g.id) === groupFilter.value)) return false
    return true
  })
})

const providerFilterItems = computed<FilterItem[]>(() => {
  const counts = countBy(filteredRowsForFacet('provider'), (row) => row.provider || 'custom')
  return toFilterItems(counts, t('modelHub.filterAll'), platformLabel)
})

const capabilityFilterItems = computed<FilterItem[]>(() => {
  const counts = countCapabilities(filteredRowsForFacet('capability'))
  return toFilterItems(counts, t('modelHub.filterAll'), capabilityLabel)
})

const groupFilterItems = computed<FilterItem[]>(() => {
  const rows = filteredRowsForFacet('group')
  const groups = new Map<string, { label: string; count: number }>()
  for (const row of rows) {
    for (const group of row.groups) {
      const key = String(group.id)
      const prev = groups.get(key)
      groups.set(key, { label: group.name, count: (prev?.count ?? 0) + 1 })
    }
  }
  const items = Array.from(groups.entries())
    .map(([value, entry]) => ({ value, label: entry.label, count: entry.count }))
    .sort((a, b) => b.count - a.count || a.label.localeCompare(b.label))
  return [{ value: 'all', label: t('modelHub.filterAll'), count: rows.length }, ...items]
})

function filteredRowsForFacet(facet: 'provider' | 'capability' | 'group'): ModelRow[] {
  const q = searchQuery.value.trim().toLowerCase()
  return modelRows.value.filter((row) => {
    if (q) {
      const haystack = [
        row.id,
        row.provider,
        row.channelName,
        row.channelDescription,
        ...row.capabilities,
        ...row.features,
        ...row.groups.map((g) => g.name)
      ].join(' ').toLowerCase()
      if (!haystack.includes(q)) return false
    }
    if (facet !== 'provider' && providerFilter.value !== 'all' && row.provider !== providerFilter.value) return false
    if (facet !== 'capability' && capabilityFilter.value !== 'all' && !row.capabilities.includes(capabilityFilter.value)) return false
    if (facet !== 'group' && groupFilter.value !== 'all' && !row.groups.some((g) => String(g.id) === groupFilter.value)) return false
    return true
  })
}

function buildModelRows(source: UserAvailableChannel[]): ModelRow[] {
  const byKey = new Map<string, ModelRow>()
  for (const channel of source) {
    for (const section of channel.platforms || []) {
      for (const model of section.supported_models || []) {
        const provider = model.platform || section.platform || 'custom'
        const key = `${provider}:${model.name}`
        const pricing = model.pricing
        const existing = byKey.get(key)
        const groups = (section.groups || []).map((group) => toGroupPrice(group, pricing, channel))
        if (existing) {
          existing.groups.push(...groups)
          existing.channelName = uniqueJoin(existing.channelName, channel.name)
          existing.channelDescription = uniqueJoin(existing.channelDescription, channel.description)
          existing.contextWindow = existing.contextWindow || model.context_window || inferContextWindow(model.name)
          existing.cheapestGroup = cheapestGroup(existing.groups, pricing?.billing_mode)
          continue
        }
        const rowGroups = [...groups]
        byKey.set(key, {
          id: model.name,
          provider,
          channelName: channel.name,
          channelDescription: channel.description || '',
          capabilities: inferCapabilities(model),
          features: inferFeatures(model),
          contextWindow: model.context_window || inferContextWindow(model.name),
          pricing,
          groups: rowGroups,
          cheapestGroup: cheapestGroup(rowGroups, pricing?.billing_mode)
        })
      }
    }
  }
  const rows = Array.from(byKey.values()).map((row) => {
    row.groups = sortGroupPrices(row.groups, row.pricing?.billing_mode)
    row.cheapestGroup = cheapestGroup(row.groups, row.pricing?.billing_mode)
    return row
  })
  return rows.sort((a, b) => {
    const modelOrder = modelRank(a.id) - modelRank(b.id)
    if (modelOrder !== 0) return modelOrder
    const providerOrder = providerRank(a.provider) - providerRank(b.provider)
    if (providerOrder !== 0) return providerOrder
    return a.id.localeCompare(b.id)
  })
}

function toGroupPrice(
  group: UserAvailableGroup,
  pricing: UserSupportedModelPricing | null,
  channel: UserAvailableChannel
): ModelGroupPrice {
  const multiplier = Number(group.rate_multiplier || 1)
  return {
    key: `${channel.name || 'channel'}:${group.id}:${group.platform}`,
    id: group.id,
    name: group.name,
    channelName: channel.name,
    channelDescription: channel.description,
    platform: group.platform,
    multiplier,
    isExclusive: group.is_exclusive,
    inputPrice: multiplyNullable(pricing?.input_price, multiplier),
    outputPrice: multiplyNullable(pricing?.output_price, multiplier),
    cacheReadPrice: multiplyNullable(pricing?.cache_read_price, multiplier),
    cacheWritePrice: multiplyNullable(pricing?.cache_write_price, multiplier),
    perRequestPrice: multiplyNullable(pricing?.per_request_price ?? pricing?.image_output_price, multiplier)
  }
}

function sortGroupPrices(groups: ModelGroupPrice[], billingMode?: BillingMode): ModelGroupPrice[] {
  return [...groups].sort((a, b) => {
    const priceOrder = groupPriceScore(a, billingMode) - groupPriceScore(b, billingMode)
    if (priceOrder !== 0) return priceOrder
    return a.name.localeCompare(b.name) || a.channelName.localeCompare(b.channelName)
  })
}

function multiplyNullable(value: number | null | undefined, multiplier: number): number | null {
  if (value == null) return null
  return value * multiplier
}

function uniqueJoin(existing: string, next: string): string {
  if (!next) return existing
  if (!existing) return next
  const parts = existing.split(' / ')
  if (parts.includes(next)) return existing
  return `${existing} / ${next}`
}

function cheapestGroup(groups: ModelGroupPrice[], billingMode?: BillingMode): ModelGroupPrice | null {
  if (groups.length === 0) return null
  const cheapest = sortGroupPrices(groups, billingMode)[0]
  if (!cheapest || !Number.isFinite(groupPriceScore(cheapest, billingMode))) return null
  return cheapest
}

function groupPriceScore(group: ModelGroupPrice, billingMode?: BillingMode): number {
  if (billingMode === BILLING_MODE_PER_REQUEST) {
    return group.perRequestPrice ?? Number.POSITIVE_INFINITY
  }
  if (group.inputPrice == null && group.outputPrice == null) return Number.POSITIVE_INFINITY
  return (group.inputPrice ?? 0) + (group.outputPrice ?? 0)
}

function inferCapabilities(model: UserSupportedModel): string[] {
  const name = model.name.toLowerCase()
  const caps = new Set<string>(['chat'])
  if (name.includes('codex') || name.includes('code')) caps.add('code')
  if (
    name.includes('vision') ||
    name.includes('image') ||
    name.includes('omni') ||
    name.includes('gpt-4o') ||
    name.includes('gemini') ||
    name.includes('claude')
  ) {
    caps.add('multimodal')
  }
  if (model.pricing?.billing_mode === BILLING_MODE_IMAGE) caps.add('image')
  return Array.from(caps)
}

function inferFeatures(model: UserSupportedModel): string[] {
  const name = model.name.toLowerCase()
  const features = new Set<string>()
  if (model.pricing?.cache_read_price != null || model.pricing?.cache_write_price != null) features.add('cache')
  if (name.includes('thinking') || name.includes('reasoning') || name.includes('o1') || name.includes('o3') || name.includes('o4')) features.add('reasoning')
  if (name.includes('web') || name.includes('search')) features.add('web')
  return Array.from(features)
}

function inferContextWindow(modelName: string): number | null {
  const name = modelName.toLowerCase()
  if (name.includes('gemini')) return 1_000_000
  if (name.includes('claude')) return 200_000
  if (name.includes('gpt-4.1') || name.includes('gpt-5')) return 400_000
  if (name.includes('gpt-4o')) return 128_000
  return null
}

function providerRank(provider: string): number {
  switch (provider) {
    case 'openai': return 1
    case 'anthropic': return 2
    case 'gemini': return 3
    case 'antigravity': return 4
    default: return 9
  }
}

function modelRank(name: string): number {
  return MAINSTREAM_MODEL_RANK.get(name.toLowerCase()) ?? MAINSTREAM_MODEL_ORDER.length
}

function countBy<T>(rows: T[], getKey: (row: T) => string): Record<string, number> {
  return rows.reduce<Record<string, number>>((acc, row) => {
    const key = getKey(row)
    acc[key] = (acc[key] || 0) + 1
    return acc
  }, {})
}

function countCapabilities(rows: ModelRow[]): Record<string, number> {
  const counts: Record<string, number> = {}
  for (const row of rows) {
    for (const cap of row.capabilities) counts[cap] = (counts[cap] || 0) + 1
  }
  return counts
}

function toFilterItems(counts: Record<string, number>, allLabel: string, labeler: (value: string) => string): FilterItem[] {
  const items = Object.entries(counts)
    .map(([value, count]) => ({ value, label: labeler(value), count }))
    .sort((a, b) => b.count - a.count || a.label.localeCompare(b.label))
  const total = Object.values(counts).reduce((sum, count) => sum + count, 0)
  return [{ value: 'all', label: allLabel, count: total }, ...items]
}

function capabilityLabel(capability: string): string {
  return t(`modelHub.capabilities.${capability}`, capability)
}

function featureLabel(feature: string): string {
  return t(`modelHub.features.${feature}`, feature)
}

function contextLabel(value: number | null): string {
  if (!value || value <= 0) return '-'
  if (value >= 1_000_000) return `${trimNumber(value / 1_000_000)}M`
  if (value >= 1_000) return `${trimNumber(value / 1_000)}K`
  return String(value)
}

function trimNumber(value: number): string {
  return Number.isInteger(value) ? String(value) : value.toFixed(1).replace(/\.0$/, '')
}

function formatMoney(value: number | null | undefined, digits = 2, targetCurrency: Currency = currency.value): string {
  if (value == null || !Number.isFinite(value)) return '-'
  const scaled = targetCurrency === 'CNY' ? value * CNY_RATE : value
  const symbol = targetCurrency === 'CNY' ? '¥' : '$'
  return `${symbol}${scaled.toFixed(digits).replace(/\.?0+$/, '')}`
}

function formatTokenPrice(value: number | null | undefined, targetCurrency: Currency = currency.value): string {
  if (value == null) return '-'
  return formatMoney(value * TOKENS_PER_MILLION, 2, targetCurrency)
}

function baseInput(row: ModelRow): string {
  if (row.pricing?.billing_mode === BILLING_MODE_PER_REQUEST) return '-'
  return formatTokenPrice(row.pricing?.input_price)
}

function baseOutput(row: ModelRow): string {
  if (row.pricing?.billing_mode === BILLING_MODE_PER_REQUEST) {
    return `${formatMoney(row.pricing?.per_request_price ?? row.pricing?.image_output_price, 4)}/req`
  }
  return formatTokenPrice(row.pricing?.output_price)
}

function groupInput(group: ModelGroupPrice, billingMode?: BillingMode): string {
  if (billingMode === BILLING_MODE_PER_REQUEST) {
    return `${formatMoney(group.perRequestPrice, 4)}/req`
  }
  return formatTokenPrice(group.inputPrice)
}

function groupOutput(group: ModelGroupPrice, billingMode?: BillingMode): string {
  if (billingMode === BILLING_MODE_PER_REQUEST) return ''
  return formatTokenPrice(group.outputPrice)
}

function discountLabel(group: ModelGroupPrice): string | null {
  if (!group.multiplier || group.multiplier >= 1) return null
  const saved = (1 - group.multiplier) * 100
  if (saved <= 0) return null
  return t('modelHub.discount', { percent: saved.toFixed(1) })
}

function toggleCurrency() {
  currency.value = currency.value === 'USD' ? 'CNY' : 'USD'
}

function toggleRow(id: string) {
  expandedRows.value = { ...expandedRows.value, [id]: !expandedRows.value[id] }
}

function viewModeButtonClass(mode: ViewMode): string {
  return [
    'inline-flex h-10 items-center gap-1.5 rounded-lg px-3 text-xs font-bold transition-colors',
    viewMode.value === mode
      ? 'bg-gray-950 text-white dark:bg-white dark:text-gray-950'
      : 'text-gray-500 hover:text-gray-950 dark:text-dark-300 dark:hover:text-white'
  ].join(' ')
}

async function copyModel(model: string) {
  try {
    await navigator.clipboard.writeText(model)
    appStore.showSuccess(t('modelHub.copySuccess'))
  } catch {
    appStore.showError(t('modelHub.copyFailed'))
  }
}

async function loadModels() {
  loading.value = true
  try {
    channels.value = await userChannelsAPI.getPublicModelHub()
    expandedRows.value = {}
  } catch (err: unknown) {
    appStore.showError(extractApiErrorMessage(err, t('modelHub.loadFailed')))
  } finally {
    loading.value = false
  }
}

onMounted(loadModels)

const FilterPanel = defineComponent({
  name: 'FilterPanel',
  props: {
    title: { type: String, required: true },
    items: { type: Array as PropType<FilterItem[]>, required: true },
    active: { type: String, required: true }
  },
  emits: ['select'],
  setup(props, { emit }) {
    return () => h('div', { class: 'rounded-2xl border border-gray-200 bg-white p-4 shadow-sm dark:border-dark-800 dark:bg-dark-900' }, [
      h('h2', { class: 'mb-3 text-xs font-extrabold uppercase tracking-[0.16em] text-gray-500 dark:text-dark-300' }, props.title),
      h('div', { class: 'space-y-1' }, props.items.map((item) =>
        h('button', {
          type: 'button',
          class: [
            'flex w-full items-center justify-between gap-3 rounded-lg px-3 py-2 text-left text-sm transition-colors',
            props.active === item.value
              ? 'bg-primary-50 font-extrabold text-primary-700 dark:bg-primary-950/40 dark:text-primary-300'
              : 'font-semibold text-gray-600 hover:bg-gray-50 hover:text-gray-950 dark:text-dark-300 dark:hover:bg-dark-800 dark:hover:text-white'
          ],
          onClick: () => emit('select', item.value)
        }, [
          h('span', { class: 'min-w-0 truncate' }, item.label),
          h('span', { class: 'shrink-0 font-mono text-xs text-gray-400' }, item.count)
        ])
      ))
    ])
  }
})

const ModelBadges = defineComponent({
  name: 'ModelBadges',
  props: {
    row: { type: Object as PropType<ModelRow>, required: true }
  },
  setup(props) {
    return () => h('div', { class: 'flex flex-wrap items-center gap-1.5' }, [
      ...props.row.capabilities.map((cap) =>
        h('span', {
          class: 'inline-flex rounded-md bg-primary-50 px-2 py-0.5 text-[10px] font-extrabold uppercase text-primary-700 dark:bg-primary-950/40 dark:text-primary-300'
        }, capabilityLabel(cap))
      ),
      ...props.row.features.map((feature) =>
        h('span', {
          class: 'inline-flex rounded-md border border-gray-200 bg-gray-50 px-2 py-0.5 text-[10px] font-bold text-gray-500 dark:border-dark-700 dark:bg-dark-800 dark:text-dark-300'
        }, featureLabel(feature))
      )
    ])
  }
})

const ModelIdentity = defineComponent({
  name: 'ModelIdentity',
  props: {
    row: { type: Object as PropType<ModelRow>, required: true }
  },
  emits: ['copy'],
  setup(props, { emit }) {
    return () => h('div', { class: 'flex min-w-0 items-center gap-3' }, [
      h('div', {
        class: [
          'flex h-9 w-9 shrink-0 items-center justify-center rounded-xl border',
          platformBadgeClass(props.row.provider)
        ]
      }, [
        h(PlatformIcon, { platform: props.row.provider as GroupPlatform, size: 'md' })
      ]),
      h('div', { class: 'min-w-0' }, [
        h('div', { class: 'flex min-w-0 items-center gap-1.5' }, [
          h('span', { class: 'break-all text-[15px] font-extrabold text-gray-950 dark:text-white' }, props.row.id),
          h('button', {
            type: 'button',
            class: 'shrink-0 rounded-md p-1 text-gray-300 transition hover:bg-gray-100 hover:text-primary-600 dark:hover:bg-dark-800 dark:hover:text-primary-300',
            title: t('modelHub.copyModel'),
            onClick: (event: Event) => {
              event.stopPropagation()
              emit('copy')
            }
          }, [h(Icon, { name: 'copy', size: 'xs' })])
        ]),
        h('div', {
          class: ['mt-0.5 text-[11px] font-extrabold uppercase tracking-[0.08em]', platformTextClass(props.row.provider)]
        }, platformLabel(props.row.provider))
      ])
    ])
  }
})

const ExpandedDetails = defineComponent({
  name: 'ExpandedDetails',
  props: {
    row: { type: Object as PropType<ModelRow>, required: true },
    currency: { type: String as PropType<Currency>, required: true }
  },
  setup(props) {
    const price = (value: number | null | undefined, token = true) =>
      token ? formatTokenPrice(value, props.currency) : formatMoney(value, 4, props.currency)

    return () => h('div', { class: 'grid gap-6 border-t border-gray-100 bg-gray-50/70 p-5 dark:border-dark-800 dark:bg-dark-950/40 lg:grid-cols-2' }, [
      h('div', [
        h('h3', { class: 'mb-3 text-[11px] font-extrabold uppercase tracking-[0.14em] text-gray-500 dark:text-dark-300' }, `${t('modelHub.basePrice')} / 1M tokens`),
        props.row.pricing?.billing_mode === BILLING_MODE_PER_REQUEST
          ? h('dl', { class: 'grid grid-cols-[auto_1fr] gap-x-4 gap-y-2 text-sm' }, [
              h('dt', { class: 'text-gray-500 dark:text-dark-300' }, t('modelHub.perRequest')),
              h('dd', { class: 'font-mono font-bold text-primary-600 dark:text-primary-300' }, price(props.row.pricing?.per_request_price ?? props.row.pricing?.image_output_price, false)),
              h('dt', { class: 'text-gray-500 dark:text-dark-300' }, t('modelHub.context')),
              h('dd', { class: 'font-mono font-semibold' }, contextLabel(props.row.contextWindow))
            ])
          : h('dl', { class: 'grid grid-cols-[auto_1fr] gap-x-4 gap-y-2 text-sm' }, [
              h('dt', { class: 'text-gray-500 dark:text-dark-300' }, t('modelHub.input')),
              h('dd', { class: 'font-mono font-semibold' }, price(props.row.pricing?.input_price)),
              h('dt', { class: 'text-gray-500 dark:text-dark-300' }, t('modelHub.output')),
              h('dd', { class: 'font-mono font-semibold' }, price(props.row.pricing?.output_price)),
              h('dt', { class: 'text-gray-500 dark:text-dark-300' }, t('modelHub.cacheRead')),
              h('dd', { class: 'font-mono font-semibold' }, price(props.row.pricing?.cache_read_price)),
              h('dt', { class: 'text-gray-500 dark:text-dark-300' }, t('modelHub.cacheWrite')),
              h('dd', { class: 'font-mono font-semibold' }, price(props.row.pricing?.cache_write_price)),
              h('dt', { class: 'text-gray-500 dark:text-dark-300' }, t('modelHub.context')),
              h('dd', { class: 'font-mono font-semibold' }, contextLabel(props.row.contextWindow))
            ])
      ]),
      props.row.groups.length > 0
        ? h('div', [
            h('h3', { class: 'mb-3 text-[11px] font-extrabold uppercase tracking-[0.14em] text-gray-500 dark:text-dark-300' }, `${t('modelHub.groupPrices')} (${props.row.groups.length})`),
            h('div', { class: 'max-h-64 overflow-y-auto rounded-xl border border-gray-200 bg-white dark:border-dark-800 dark:bg-dark-900' },
              props.row.groups.map((group, index) => {
                const discount = discountLabel(group)
                return h('div', {
                  class: [
                    'grid grid-cols-[28px_minmax(0,1fr)_auto] items-start gap-3 border-b border-gray-100 px-3 py-2.5 text-sm last:border-b-0 dark:border-dark-800',
                    props.row.cheapestGroup?.key === group.key ? 'bg-emerald-50/80 dark:bg-emerald-950/20' : ''
                  ]
                }, [
                  h('span', { class: 'font-mono text-xs text-gray-400' }, String(index + 1).padStart(2, '0')),
                  h('div', { class: 'min-w-0' }, [
                    h('div', { class: 'truncate font-bold text-gray-900 dark:text-white' }, [
                      group.name,
                      h('span', { class: 'ml-1 font-mono text-xs font-semibold text-gray-400' }, `x${group.multiplier.toFixed(2)}`),
                      props.row.cheapestGroup?.key === group.key
                        ? h('span', { class: 'ml-2 rounded-full bg-emerald-100 px-1.5 py-0.5 text-[10px] font-extrabold text-emerald-700 dark:bg-emerald-900/40 dark:text-emerald-300' }, t('modelHub.lowest'))
                        : null,
                      discount
                        ? h('span', { class: 'ml-2 rounded-full bg-orange-50 px-1.5 py-0.5 text-[10px] font-extrabold text-orange-700 dark:bg-orange-950/30 dark:text-orange-300' }, discount)
                        : null
                    ]),
                    h('div', { class: 'mt-0.5 truncate text-[11px] font-semibold text-gray-400' }, [
                      group.isExclusive ? t('modelHub.exclusiveGroup') : t('modelHub.publicGroup'),
                      group.channelName ? ` · ${group.channelName}` : ''
                    ])
                  ]),
                  h('div', { class: 'text-right font-mono text-xs font-bold tabular-nums text-gray-900 dark:text-white' }, [
                    groupInput(group, props.row.pricing?.billing_mode),
                    groupOutput(group, props.row.pricing?.billing_mode)
                      ? h('span', { class: 'text-gray-400' }, ` / ${groupOutput(group, props.row.pricing?.billing_mode)}`)
                      : null
                  ])
                ])
              })
            )
          ])
        : null
    ])
  }
})

const ModelListRow = defineComponent({
  name: 'ModelListRow',
  props: {
    row: { type: Object as PropType<ModelRow>, required: true },
    index: { type: Number, required: true },
    currency: { type: String as PropType<Currency>, required: true },
    expanded: { type: Boolean, required: true }
  },
  emits: ['toggle', 'copy'],
  setup(props, { emit }) {
    return () => h('div', {
      class: ['border-b border-gray-100 last:border-b-0 dark:border-dark-800', props.expanded ? 'bg-gray-50/50 dark:bg-dark-950/30' : ''],
      style: { animationDelay: `${Math.min(props.index * 24, 360)}ms` }
    }, [
      h('button', {
        type: 'button',
        class: 'grid w-full grid-cols-[minmax(260px,2fr)_minmax(140px,1fr)_110px_110px_90px_130px_32px] items-center gap-3 px-5 py-4 text-left transition hover:bg-gray-50 dark:hover:bg-dark-800/60',
        onClick: () => emit('toggle')
      }, [
        h(ModelIdentity, { row: props.row, onCopy: () => emit('copy') }),
        h(ModelBadges, { row: props.row }),
        h('div', { class: 'text-right font-mono text-sm font-bold tabular-nums' }, baseInput(props.row)),
        h('div', { class: 'text-right font-mono text-sm font-bold tabular-nums' }, baseOutput(props.row)),
        h('div', { class: 'text-right font-mono text-sm font-semibold text-gray-700 dark:text-dark-100' }, contextLabel(props.row.contextWindow)),
        h('div', { class: 'text-right' }, [
          h('span', { class: 'font-mono text-sm font-bold' }, props.row.groups.length || '-'),
          props.row.cheapestGroup
            ? h('span', { class: 'ml-1.5 rounded-full bg-emerald-50 px-1.5 py-0.5 text-[11px] font-bold text-emerald-700 dark:bg-emerald-950/30 dark:text-emerald-300' }, groupInput(props.row.cheapestGroup, props.row.pricing?.billing_mode))
            : null
        ]),
        h(Icon, {
          name: 'chevronDown',
          size: 'xs',
          class: ['ml-auto text-gray-400 transition-transform', props.expanded ? 'rotate-180' : '']
        })
      ]),
      props.expanded ? h(ExpandedDetails, { row: props.row, currency: props.currency }) : null
    ])
  }
})

const ModelCard = defineComponent({
  name: 'ModelCard',
  props: {
    row: { type: Object as PropType<ModelRow>, required: true },
    index: { type: Number, required: true },
    currency: { type: String as PropType<Currency>, required: true },
    expanded: { type: Boolean, required: true }
  },
  emits: ['toggle', 'copy'],
  setup(props, { emit }) {
    return () => h('article', {
      class: 'rounded-2xl border border-gray-200 bg-white p-5 shadow-sm transition hover:border-primary-200 hover:shadow-lg hover:shadow-primary-500/10 dark:border-dark-800 dark:bg-dark-900',
      style: { animationDelay: `${Math.min(props.index * 24, 360)}ms` }
    }, [
      props.index === 0 && !searchQuery.value && providerFilter.value === 'all' && capabilityFilter.value === 'all'
        ? h('span', { class: 'mb-3 inline-flex rounded-full bg-primary-600 px-2.5 py-0.5 text-[10px] font-extrabold uppercase tracking-[0.12em] text-white' }, 'Hot')
        : null,
      h('div', { class: 'flex items-start justify-between gap-3' }, [
        h(ModelIdentity, { row: props.row, onCopy: () => emit('copy') })
      ]),
      h('div', { class: 'mt-4' }, [h(ModelBadges, { row: props.row })]),
      props.row.pricing?.billing_mode === BILLING_MODE_PER_REQUEST
        ? h('div', { class: 'mt-4 rounded-xl bg-gray-50 px-3 py-3 dark:bg-dark-800/70' }, [
            h('div', { class: 'text-[10px] font-extrabold uppercase tracking-[0.08em] text-gray-400' }, t('modelHub.perRequest')),
            h('div', { class: 'mt-1 font-mono text-lg font-black text-primary-600 dark:text-primary-300' }, baseOutput(props.row))
          ])
        : h('div', { class: 'mt-4 grid grid-cols-2 overflow-hidden rounded-xl border border-gray-100 dark:border-dark-800' }, [
            h('div', { class: 'bg-gray-50 px-3 py-3 dark:bg-dark-800/70' }, [
              h('div', { class: 'text-[10px] font-extrabold uppercase tracking-[0.08em] text-gray-400' }, `${t('modelHub.input')} / 1M`),
              h('div', { class: 'mt-1 font-mono text-base font-black tabular-nums' }, baseInput(props.row))
            ]),
            h('div', { class: 'border-l border-gray-100 bg-gray-50 px-3 py-3 dark:border-dark-800 dark:bg-dark-800/70' }, [
              h('div', { class: 'text-[10px] font-extrabold uppercase tracking-[0.08em] text-gray-400' }, `${t('modelHub.output')} / 1M`),
              h('div', { class: 'mt-1 font-mono text-base font-black tabular-nums' }, baseOutput(props.row))
            ])
          ]),
      h('div', { class: 'mt-3 flex flex-wrap items-center justify-between gap-2 text-xs font-semibold text-gray-500 dark:text-dark-300' }, [
        h('span', [t('modelHub.context'), ' ', h('span', { class: 'font-mono font-bold text-gray-900 dark:text-white' }, contextLabel(props.row.contextWindow))]),
        h('span', [props.row.groups.length, ' ', t('modelHub.groupsUnit')])
      ]),
      props.row.cheapestGroup
        ? h('button', {
            type: 'button',
            class: 'mt-4 flex w-full items-center justify-between gap-3 rounded-xl border border-emerald-200 bg-emerald-50 px-3 py-2.5 text-left transition hover:bg-emerald-100/70 dark:border-emerald-900/50 dark:bg-emerald-950/20 dark:hover:bg-emerald-950/30',
            onClick: () => emit('toggle')
          }, [
            h('span', { class: 'min-w-0' }, [
              h('span', { class: 'mr-2 text-[10px] font-extrabold uppercase tracking-[0.1em] text-emerald-700 dark:text-emerald-300' }, t('modelHub.lowest')),
              h('span', { class: 'truncate text-xs font-bold text-gray-900 dark:text-white' }, props.row.cheapestGroup.name),
              h('span', { class: 'ml-1 font-mono text-[11px] font-semibold text-gray-400' }, `x${props.row.cheapestGroup.multiplier.toFixed(2)}`)
            ]),
            h('span', { class: 'flex shrink-0 items-center gap-2 font-mono text-xs font-black text-emerald-700 dark:text-emerald-300' }, [
              groupInput(props.row.cheapestGroup, props.row.pricing?.billing_mode),
              h(Icon, { name: 'chevronDown', size: 'xs', class: ['transition-transform', props.expanded ? 'rotate-180' : ''] })
            ])
          ])
        : null,
      props.expanded ? h(ExpandedDetails, { row: props.row, currency: props.currency }) : null
    ])
  }
})
</script>
