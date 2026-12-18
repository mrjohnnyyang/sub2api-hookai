<template>
  <div class="min-h-screen bg-gray-50 text-gray-950 dark:bg-dark-950 dark:text-white">
    <LandingNav />

    <main class="px-4 py-10 sm:px-6 lg:px-8">
      <div class="mx-auto max-w-7xl">
        <section class="flex flex-col gap-6 lg:flex-row lg:items-end lg:justify-between">
          <div class="max-w-3xl">
            <p class="text-sm font-extrabold uppercase tracking-[0.22em] text-primary-600 dark:text-primary-300">
              状态监控
            </p>
            <h1 class="mt-4 text-4xl font-black tracking-normal text-gray-950 dark:text-white md:text-5xl">
              实时线路状态
            </h1>
            <p class="mt-5 text-base font-semibold leading-8 text-gray-600 dark:text-dark-300">
              状态页读取后台监控任务的真实结果，展示当前可用渠道、主模型状态、近期可用率和最近检测时间。
            </p>
          </div>

          <div class="flex flex-wrap items-center gap-3">
            <div :class="overallBadgeClass">
              <span :class="overallDotClass"></span>
              {{ overallLabel }}
            </div>
            <button
              type="button"
              class="inline-flex items-center justify-center rounded-xl border border-gray-200 bg-white px-4 py-3 text-sm font-extrabold text-gray-800 transition hover:border-primary-200 hover:text-primary-700 disabled:cursor-not-allowed disabled:opacity-60 dark:border-dark-800 dark:bg-dark-900 dark:text-dark-100 dark:hover:text-primary-300"
              :disabled="loading"
              @click="loadMonitors"
            >
              <Icon name="refresh" size="sm" class="mr-2" :class="{ 'animate-spin': loading }" />
              刷新
            </button>
          </div>
        </section>

        <section class="mt-8 grid gap-4 md:grid-cols-4">
          <div v-for="metric in summaryMetrics" :key="metric.label" class="rounded-xl border border-gray-200 bg-white p-5 shadow-sm dark:border-dark-800 dark:bg-dark-900">
            <p class="text-sm font-bold text-gray-500 dark:text-dark-400">{{ metric.label }}</p>
            <p class="mt-3 text-3xl font-black text-gray-950 dark:text-white">{{ metric.value }}</p>
            <p class="mt-2 text-sm leading-6 text-gray-500 dark:text-dark-400">{{ metric.desc }}</p>
          </div>
        </section>

        <section class="mt-8 rounded-xl border border-gray-200 bg-white shadow-sm dark:border-dark-800 dark:bg-dark-900">
          <div class="flex flex-col gap-4 border-b border-gray-100 p-5 dark:border-dark-800 lg:flex-row lg:items-center lg:justify-between">
            <div>
              <h2 class="text-xl font-black text-gray-950 dark:text-white">服务状态</h2>
              <p class="mt-1 text-sm leading-6 text-gray-500 dark:text-dark-400">
                数据来自后台渠道监控配置，最新检测点在左侧显示，状态格按时间从新到旧排列。
              </p>
            </div>
            <div class="text-sm font-bold text-gray-500 dark:text-dark-400">
              最后刷新：{{ refreshedLabel }}
            </div>
          </div>

          <div v-if="loading && monitors.length === 0" class="grid gap-4 p-5 lg:grid-cols-3">
            <div v-for="idx in 6" :key="idx" class="h-40 animate-pulse rounded-xl bg-gray-100 dark:bg-dark-800"></div>
          </div>

          <div v-else-if="error" class="p-8">
            <div class="rounded-xl border border-red-200 bg-red-50 p-5 text-red-700 dark:border-red-900/60 dark:bg-red-950/30 dark:text-red-300">
              <div class="flex items-start gap-3">
                <Icon name="exclamationTriangle" size="md" class="mt-0.5 shrink-0" />
                <div>
                  <h3 class="font-black">状态数据加载失败</h3>
                  <p class="mt-2 text-sm leading-6">{{ error }}</p>
                </div>
              </div>
            </div>
          </div>

          <div v-else-if="monitors.length === 0" class="p-8">
            <div class="rounded-xl border border-gray-200 bg-gray-50 p-8 text-center dark:border-dark-800 dark:bg-dark-950/60">
              <Icon name="server" size="xl" class="mx-auto text-gray-400 dark:text-dark-500" />
              <h3 class="mt-4 text-lg font-black text-gray-950 dark:text-white">暂无公开监控数据</h3>
              <p class="mt-2 text-sm leading-6 text-gray-500 dark:text-dark-400">
                当前后台没有启用的渠道监控，或监控功能尚未开启。
              </p>
            </div>
          </div>

          <div v-else class="divide-y divide-gray-100 dark:divide-dark-800">
            <section v-for="group in providerGroups" :key="group.provider" class="p-5">
              <div class="flex flex-col gap-4 lg:flex-row lg:items-center lg:justify-between">
                <div class="flex items-center gap-4">
                  <span
                    class="flex h-11 w-11 items-center justify-center rounded-xl"
                    :class="[providerGradient(group.provider), providerTintClass(group.provider)]"
                  >
                    <ProviderIcon :provider="group.provider" :size="22" />
                  </span>
                  <div>
                    <h3 class="text-lg font-black text-gray-950 dark:text-white">{{ providerLabel(group.provider) }}</h3>
                    <p class="mt-1 text-sm text-gray-500 dark:text-dark-400">
                      {{ group.items.length }} 个监控渠道，近期平均可用率 {{ formatPercent(group.availability) }}
                    </p>
                  </div>
                </div>
                <div class="grid grid-cols-3 gap-3 text-right sm:min-w-[360px]">
                  <div>
                    <p class="text-xs font-bold uppercase tracking-[0.12em] text-gray-400">可用率</p>
                    <p class="mt-1 font-black" :class="availabilityTextClass(group.availability)">
                      {{ formatPercent(group.availability) }}
                    </p>
                  </div>
                  <div>
                    <p class="text-xs font-bold uppercase tracking-[0.12em] text-gray-400">平均延迟</p>
                    <p class="mt-1 font-black text-gray-950 dark:text-white">{{ formatLatencyWithUnit(group.latency) }}</p>
                  </div>
                  <div>
                    <p class="text-xs font-bold uppercase tracking-[0.12em] text-gray-400">状态</p>
                    <p class="mt-1 font-black" :class="statusTextClass(group.status)">{{ statusLabel(group.status) }}</p>
                  </div>
                </div>
              </div>

              <div class="mt-5 grid gap-3 xl:grid-cols-2">
                <article
                  v-for="item in group.items"
                  :key="item.id"
                  class="rounded-xl border border-gray-200 bg-gray-50 p-4 dark:border-dark-800 dark:bg-dark-950/60"
                >
                  <div class="flex flex-col gap-4 lg:flex-row lg:items-start lg:justify-between">
                    <div class="min-w-0">
                      <div class="flex flex-wrap items-center gap-2">
                        <span class="font-black text-gray-950 dark:text-white">{{ monitorDisplayName(item.name, item.provider) }}</span>
                        <span class="rounded-full bg-white px-2 py-0.5 text-xs font-bold text-gray-500 ring-1 ring-gray-200 dark:bg-dark-900 dark:text-dark-300 dark:ring-dark-700">
                          {{ item.group_name || '默认分组' }}
                        </span>
                        <span :class="['rounded-full px-2 py-0.5 text-xs font-black', statusBadgeClass(item.primary_status)]">
                          {{ statusLabel(item.primary_status) }}
                        </span>
                      </div>
                      <p class="mt-2 text-sm leading-6 text-gray-500 dark:text-dark-400">
                        主模型：{{ item.primary_model || '未配置' }}
                      </p>
                      <div v-if="item.extra_models.length" class="mt-2 flex flex-wrap gap-1.5">
                        <span
                          v-for="extra in item.extra_models"
                          :key="`${item.id}-${extra.model}`"
                          class="rounded-md bg-white px-2 py-1 text-xs font-bold text-gray-500 ring-1 ring-gray-200 dark:bg-dark-900 dark:text-dark-300 dark:ring-dark-700"
                        >
                          {{ extra.model }} · {{ statusLabel(extra.status) }}
                        </span>
                      </div>
                    </div>
                    <div class="grid min-w-[180px] grid-cols-2 gap-3 text-right">
                      <div>
                        <p class="text-xs font-bold text-gray-400">近期可用率</p>
                        <p class="mt-1 font-black" :class="availabilityTextClass(displayAvailability(item))">
                          {{ formatPercent(displayAvailability(item)) }}
                        </p>
                      </div>
                      <div>
                        <p class="text-xs font-bold text-gray-400">延迟</p>
                        <p class="mt-1 font-black text-gray-950 dark:text-white">{{ formatLatencyWithUnit(item.primary_latency_ms) }}</p>
                      </div>
                    </div>
                  </div>

                  <div class="mt-4 flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
                    <div class="flex min-h-7 gap-1">
                      <span
                        v-for="(point, index) in timelinePoints(item)"
                        :key="`${item.id}-${point.checked_at}-${index}`"
                        :class="timelineClass(point.status)"
                        :title="timelineTitle(point)"
                      ></span>
                    </div>
                    <p class="text-sm font-bold text-gray-500 dark:text-dark-400">
                      最近检测：{{ lastCheckedLabel(item) }}
                    </p>
                  </div>
                </article>
              </div>
            </section>
          </div>
        </section>

        <section class="mt-8 grid gap-4 lg:grid-cols-3">
          <div v-for="note in notes" :key="note.title" class="rounded-xl border border-gray-200 bg-white p-5 shadow-sm dark:border-dark-800 dark:bg-dark-900">
            <Icon :name="note.icon" size="md" class="text-primary-600 dark:text-primary-300" />
            <h2 class="mt-3 font-black text-gray-950 dark:text-white">{{ note.title }}</h2>
            <p class="mt-2 text-sm leading-6 text-gray-600 dark:text-dark-300">{{ note.desc }}</p>
          </div>
        </section>
      </div>
    </main>

    <LandingFooter />
  </div>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import LandingNav from '@/components/public/LandingNav.vue'
import LandingFooter from '@/components/public/LandingFooter.vue'
import Icon from '@/components/icons/Icon.vue'
import ProviderIcon from '@/components/user/monitor/ProviderIcon.vue'
import { publicList, type MonitorTimelinePoint, type MonitorStatus, type Provider, type UserMonitorView } from '@/api/channelMonitor'
import { monitorDisplayName, recentAvailabilityPct, useChannelMonitorFormat, providerGradient } from '@/composables/useChannelMonitorFormat'
import {
  PROVIDER_ANTHROPIC,
  PROVIDER_GEMINI,
  PROVIDER_OPENAI,
  STATUS_DEGRADED,
  STATUS_ERROR,
  STATUS_FAILED,
  STATUS_OPERATIONAL,
} from '@/constants/channelMonitor'

interface ProviderGroup {
  provider: Provider
  items: UserMonitorView[]
  availability: number | null
  latency: number | null
  status: MonitorStatus | ''
}

interface SummaryMetric {
  label: string
  value: string
  desc: string
}

const REFRESH_INTERVAL_MS = 60_000
const TIMELINE_LIMIT = 24

const monitors = ref<UserMonitorView[]>([])
const loading = ref(false)
const error = ref('')
const refreshedAt = ref<Date | null>(null)
let abortController: AbortController | null = null
let refreshTimer: number | null = null

const {
  statusLabel,
  statusBadgeClass,
  providerLabel,
  formatLatency,
  formatPercent,
  formatRelativeTime,
} = useChannelMonitorFormat()

const notes = [
  { title: '真实监控数据', desc: '公开状态页直接读取后台启用的渠道监控结果，不使用静态模拟状态。', icon: 'server' },
  { title: '按协议分组', desc: 'OpenAI、Anthropic、Gemini 分组展示，便于定位客户端和模型链路。', icon: 'grid' },
  { title: '生产调用建议', desc: '状态波动时建议开启重试、降低并发，或切换可用分组与备用模型。', icon: 'shield' }
] as const

const providerOrder: Provider[] = [PROVIDER_OPENAI, PROVIDER_ANTHROPIC, PROVIDER_GEMINI]

const providerGroups = computed<ProviderGroup[]>(() => {
  const grouped = new Map<Provider, UserMonitorView[]>()
  for (const item of monitors.value) {
    const provider = item.provider
    const list = grouped.get(provider) ?? []
    list.push(item)
    grouped.set(provider, list)
  }

  return [...grouped.entries()]
    .sort(([a], [b]) => providerRank(a) - providerRank(b))
    .map(([provider, items]) => ({
      provider,
      items,
      availability: average(items.map(item => displayAvailability(item))),
      latency: average(items.map(item => item.primary_latency_ms)),
      status: aggregateStatus(items.map(item => item.primary_status)),
    }))
})

const overallStatus = computed<MonitorStatus | ''>(() =>
  aggregateStatus(monitors.value.map(item => item.primary_status))
)

const overallAvailability = computed(() => average(monitors.value.map(item => displayAvailability(item))))
const overallLatency = computed(() => average(monitors.value.map(item => item.primary_latency_ms)))
const incidentCount = computed(() => monitors.value.filter(item =>
  item.primary_status === STATUS_FAILED || item.primary_status === STATUS_ERROR
).length)

const summaryMetrics = computed<SummaryMetric[]>(() => [
  { label: '总体可用率', value: formatPercent(overallAvailability.value), desc: '启用监控渠道最近检测点平均值' },
  { label: '监控渠道', value: String(monitors.value.length), desc: '后台启用的公开监控项' },
  { label: '平均延迟', value: formatLatencyWithUnit(overallLatency.value), desc: '主模型最近一次检测延迟' },
  { label: '异常渠道', value: String(incidentCount.value), desc: '当前 failed/error 状态数量' },
])

const overallLabel = computed(() => {
  if (loading.value && monitors.value.length === 0) return '正在读取实时状态'
  if (error.value) return '状态读取失败'
  if (monitors.value.length === 0) return '暂无监控数据'
  return statusLabel(overallStatus.value)
})

const overallBadgeClass = computed(() => {
  const base = 'rounded-xl border px-4 py-3 text-sm font-extrabold'
  if (error.value || overallStatus.value === STATUS_FAILED || overallStatus.value === STATUS_ERROR) {
    return `${base} border-red-200 bg-red-50 text-red-700 dark:border-red-900/70 dark:bg-red-950/30 dark:text-red-300`
  }
  if (overallStatus.value === STATUS_DEGRADED) {
    return `${base} border-amber-200 bg-amber-50 text-amber-700 dark:border-amber-900/70 dark:bg-amber-950/30 dark:text-amber-300`
  }
  if (overallStatus.value === STATUS_OPERATIONAL) {
    return `${base} border-emerald-200 bg-emerald-50 text-emerald-700 dark:border-emerald-900/70 dark:bg-emerald-950/30 dark:text-emerald-300`
  }
  return `${base} border-gray-200 bg-white text-gray-600 dark:border-dark-800 dark:bg-dark-900 dark:text-dark-300`
})

const overallDotClass = computed(() => {
  const base = 'mr-2 inline-block h-2 w-2 rounded-full'
  if (error.value || overallStatus.value === STATUS_FAILED || overallStatus.value === STATUS_ERROR) return `${base} bg-red-500`
  if (overallStatus.value === STATUS_DEGRADED) return `${base} bg-amber-400`
  if (overallStatus.value === STATUS_OPERATIONAL) return `${base} bg-emerald-500`
  return `${base} bg-gray-400`
})

const refreshedLabel = computed(() => {
  if (!refreshedAt.value) return loading.value ? '读取中' : '尚未刷新'
  return refreshedAt.value.toLocaleString('zh-CN', { hour12: false })
})

async function loadMonitors() {
  abortController?.abort()
  abortController = new AbortController()
  loading.value = true
  error.value = ''
  try {
    const res = await publicList({ signal: abortController.signal })
    monitors.value = res.items
    refreshedAt.value = new Date()
  } catch (err: any) {
    if (err?.code === 'ERR_CANCELED') return
    error.value = err?.message || '无法读取公开监控接口，请稍后重试。'
  } finally {
    loading.value = false
  }
}

function providerRank(provider: Provider): number {
  const index = providerOrder.indexOf(provider)
  return index === -1 ? providerOrder.length : index
}

function average(values: Array<number | null | undefined>): number | null {
  const valid = values.filter((value): value is number => value !== null && value !== undefined && !Number.isNaN(value))
  if (!valid.length) return null
  return valid.reduce((sum, value) => sum + value, 0) / valid.length
}

function displayAvailability(item: UserMonitorView): number | null {
  return recentAvailabilityPct(item.timeline, TIMELINE_LIMIT) ?? item.availability_7d
}

function aggregateStatus(values: Array<MonitorStatus | ''>): MonitorStatus | '' {
  if (!values.length) return ''
  if (values.some(value => value === STATUS_FAILED || value === STATUS_ERROR)) return STATUS_FAILED
  if (values.some(value => value === STATUS_DEGRADED)) return STATUS_DEGRADED
  if (values.some(value => value === STATUS_OPERATIONAL)) return STATUS_OPERATIONAL
  return ''
}

function formatLatencyWithUnit(ms: number | null | undefined): string {
  const value = formatLatency(ms)
  return value === '-' ? value : `${value}s`
}

function providerTintClass(provider: string): string {
  switch (provider) {
    case PROVIDER_OPENAI:
      return 'text-emerald-600 dark:text-emerald-300'
    case PROVIDER_ANTHROPIC:
      return 'text-orange-600 dark:text-orange-300'
    case PROVIDER_GEMINI:
      return 'text-sky-600 dark:text-sky-300'
    default:
      return 'text-gray-500 dark:text-gray-300'
  }
}

function statusTextClass(status: MonitorStatus | ''): string {
  if (status === STATUS_OPERATIONAL) return 'text-emerald-600 dark:text-emerald-300'
  if (status === STATUS_DEGRADED) return 'text-amber-600 dark:text-amber-300'
  if (status === STATUS_FAILED || status === STATUS_ERROR) return 'text-red-600 dark:text-red-300'
  return 'text-gray-500 dark:text-dark-300'
}

function availabilityTextClass(value: number | null | undefined): string {
  if (value == null || Number.isNaN(value)) return 'text-gray-500 dark:text-dark-300'
  if (value >= 99) return 'text-emerald-600 dark:text-emerald-300'
  if (value >= 95) return 'text-amber-600 dark:text-amber-300'
  return 'text-red-600 dark:text-red-300'
}

function timelinePoints(item: UserMonitorView): MonitorTimelinePoint[] {
  return item.timeline.slice(0, TIMELINE_LIMIT)
}

function timelineClass(status: MonitorStatus): string {
  const base = 'block h-7 w-1.5 rounded-full sm:w-2'
  if (status === STATUS_OPERATIONAL) return `${base} bg-emerald-500`
  if (status === STATUS_DEGRADED) return `${base} bg-amber-400`
  if (status === STATUS_FAILED || status === STATUS_ERROR) return `${base} bg-red-500`
  return `${base} bg-gray-300 dark:bg-dark-700`
}

function timelineTitle(point: MonitorTimelinePoint): string {
  return `${statusLabel(point.status)} · ${formatLatencyWithUnit(point.latency_ms)} · ${new Date(point.checked_at).toLocaleString('zh-CN', { hour12: false })}`
}

function lastCheckedLabel(item: UserMonitorView): string {
  const latest = item.timeline[0]
  if (!latest) return '暂无记录'
  return formatRelativeTime(latest.checked_at)
}

onMounted(() => {
  loadMonitors()
  refreshTimer = window.setInterval(loadMonitors, REFRESH_INTERVAL_MS)
})

onBeforeUnmount(() => {
  abortController?.abort()
  if (refreshTimer !== null) {
    window.clearInterval(refreshTimer)
  }
})
</script>
