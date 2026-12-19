<template>
  <section
    ref="galleryRootRef"
    class="rounded-2xl border border-gray-200/80 bg-white/95 p-5 shadow-sm transition-colors dark:border-dark-700/80 dark:bg-dark-800/90"
  >
    <!-- Header -->
    <div class="flex flex-wrap items-center justify-between gap-3">
      <div class="flex flex-wrap items-center gap-2.5">
        <h2 class="text-base font-semibold tracking-tight text-gray-900 dark:text-white">
          最近作品
        </h2>
        <span
          class="inline-flex items-center gap-1.5 rounded-full px-2.5 py-0.5 text-xs font-medium"
          :class="
            state.interval_minutes === 0 && !state.running
              ? 'bg-gray-100 text-gray-600 dark:bg-dark-700 dark:text-dark-300'
              : 'bg-emerald-50 text-emerald-700 dark:bg-emerald-950/50 dark:text-emerald-300'
          "
        >
          <span
            class="h-1.5 w-1.5 rounded-full"
            :class="
              state.running
                ? 'animate-ping bg-amber-500'
                : state.interval_minutes === 0
                  ? 'bg-gray-400'
                  : 'bg-emerald-500'
            "
          />
          <template v-if="state.running">
            正在现场创作 {{ state.running_model || '模型作品' }}…
          </template>
          <template v-else-if="state.interval_minutes === 0">
            自动创作已暂停 · {{ state.models.length }} 模型
          </template>
          <template v-else>
            {{ intervalShortLabel }}轮测 · {{ state.models.length }} 模型
          </template>
        </span>
      </div>

      <div class="flex flex-wrap items-center gap-2.5 text-xs text-gray-500 dark:text-dark-400">
        <span class="hidden sm:inline">
          {{ scheduleSubtitle }}
        </span>

        <div class="flex flex-wrap items-center gap-1.5">
          <select
            v-if="authStore.isAdmin"
            :value="state.interval_minutes"
            title="切换自动创作频率"
            aria-label="切换自动创作频率"
            class="rounded-lg border border-gray-200 bg-gray-50 px-2 py-1 text-xs text-gray-700 outline-none focus:border-primary-500 disabled:opacity-50 dark:border-dark-600 dark:bg-dark-900 dark:text-dark-200"
            :disabled="savingInterval"
            @change="handleIntervalChange"
          >
            <option v-for="opt in intervalOptions" :key="opt.value" :value="opt.value">
              频率：{{ opt.label }}
            </option>
          </select>

          <select
            v-if="authStore.isAdmin"
            v-model="selectedTriggerModel"
            class="rounded-lg border border-gray-200 bg-gray-50 px-2 py-1 text-xs text-gray-700 outline-none focus:border-primary-500 dark:border-dark-600 dark:bg-dark-900 dark:text-dark-200"
            :disabled="triggering || state.running"
          >
            <option value="">下一轮 ({{ state.next_model || '自动' }})</option>
            <option v-for="m in state.models" :key="m" :value="m">{{ m }}</option>
            <option value="all">全部模型各测 1 次</option>
          </select>

          <button
            v-if="authStore.isAdmin"
            type="button"
            class="inline-flex items-center gap-1 rounded-lg border border-primary-200 bg-primary-50 px-2.5 py-1 text-xs font-medium text-primary-700 transition hover:bg-primary-100 disabled:cursor-not-allowed disabled:opacity-50 dark:border-primary-800/60 dark:bg-primary-950/40 dark:text-primary-300 dark:hover:bg-primary-900/50"
            :disabled="triggering || state.running"
            @click="handleTrigger"
          >
            <svg
              v-if="triggering || state.running"
              class="h-3.5 w-3.5 animate-spin"
              viewBox="0 0 24 24"
              fill="none"
              stroke="currentColor"
              stroke-width="2"
            >
              <path stroke-linecap="round" d="M21 12a9 9 0 1 1-6.219-8.56" />
            </svg>
            <svg
              v-else
              class="h-3.5 w-3.5"
              viewBox="0 0 24 24"
              fill="none"
              stroke="currentColor"
              stroke-width="2"
            >
              <polygon points="6 4 20 12 6 20 6 4" fill="currentColor" stroke="none" />
            </svg>
            <span>{{ state.running ? '生成中' : '立即测一次' }}</span>
          </button>

          <button
            type="button"
            class="inline-flex items-center justify-center rounded-lg border border-gray-200 p-1 text-gray-500 transition hover:bg-gray-100 hover:text-gray-700 dark:border-dark-600 dark:text-dark-300 dark:hover:bg-dark-700"
            title="刷新作品列表"
            :disabled="loading"
            @click="loadShowcase(false)"
          >
            <svg
              class="h-3.5 w-3.5"
              :class="{ 'animate-spin': loading }"
              viewBox="0 0 24 24"
              fill="none"
              stroke="currentColor"
              stroke-width="2"
            >
              <path stroke-linecap="round" stroke-linejoin="round" d="M4 4v5h.582m15.356 2A8.001 8.001 0 0 0 4.582 9m0 0H9m11 11v-5h-.581m0 0a8.003 8.003 0 0 1-15.357-2m15.357 2H15" />
            </svg>
          </button>
        </div>
      </div>
    </div>

    <p v-if="authStore.isAdmin && state.last_error" class="mt-2.5 rounded-lg bg-amber-50 px-3 py-1.5 text-xs text-amber-700 dark:bg-amber-950/40 dark:text-amber-300">
      最近一次采样异常：{{ state.last_error }}
    </p>

    <!-- Loading skeleton -->
    <div v-if="loading && state.total_count === 0" class="mt-4 grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-4">
      <div
        v-for="n in 4"
        :key="n"
        class="aspect-[16/10] animate-pulse rounded-xl bg-gray-100 dark:bg-dark-700/60"
      />
    </div>

    <!-- Empty state -->
    <div
      v-else-if="visibleGroups.length === 0"
      class="mt-4 rounded-xl border border-dashed border-gray-200 py-10 text-center text-sm text-gray-500 dark:border-dark-700 dark:text-dark-400"
    >
      {{ state.interval_minutes === 0 ? '暂无测智作品，当前已暂停自动采样，可手动点击「立即测一次」。' : `暂无测智作品，系统${intervalShortLabel}自动采样生成。` }}
    </div>

    <!-- Grouped Artwork Rows -->
    <div v-else class="mt-4 space-y-5">
      <div v-for="group in visibleGroups" :key="group.model">
        <div class="mb-2.5 flex items-center justify-between gap-2">
          <div class="flex items-center gap-2">
            <span class="font-mono text-xs font-semibold text-gray-700 dark:text-dark-200">
              {{ group.model }}
            </span>
            <span class="text-[11px] text-gray-400 dark:text-dark-500">
              最近 {{ group.items.length }} 份
            </span>
          </div>
          <span
            v-if="group.items[0]"
            class="text-[11px] text-gray-400 dark:text-dark-500"
          >
            最新 {{ formatRelativeTime(group.items[0].created_at) }}
          </span>
        </div>

        <div
          v-if="group.items.length === 0"
          class="rounded-xl border border-dashed border-gray-200/80 px-4 py-5 text-xs text-gray-400 dark:border-dark-700 dark:text-dark-500"
        >
          等待轮转采样中…
        </div>

        <div
          v-else
          class="grid grid-cols-1 gap-3.5 sm:grid-cols-2 md:grid-cols-3 lg:grid-cols-4 xl:grid-cols-5"
        >
          <button
            v-for="item in group.items"
            :key="item.id"
            type="button"
            class="group flex flex-col overflow-hidden rounded-xl border border-gray-200/80 bg-gray-50/70 text-left transition-[transform,box-shadow,border-color] duration-200 hover:-translate-y-0.5 hover:border-primary-300 hover:shadow-md focus:outline-none focus:ring-2 focus:ring-primary-500/40 dark:border-dark-700 dark:bg-dark-900/60 dark:hover:border-primary-700"
            @click="openModal(item)"
          >
            <!-- Scaled 16:10 sandboxed static-frame thumbnail (full 60fps animation runs in modal) -->
            <div
              class="relative aspect-[16/10] w-full overflow-hidden bg-gradient-to-b from-sky-50 to-emerald-50 dark:from-dark-900 dark:to-dark-800"
              style="contain: strict"
            >
              <iframe
                v-if="(item.render_url || item.html) && shouldMountThumb(item.id)"
                :src="previewRenderURL(item)"
                :srcdoc="item.render_url ? undefined : item.html"
                sandbox="allow-scripts"
                referrerpolicy="no-referrer"
                loading="lazy"
                tabindex="-1"
                :title="`${item.model} - ${item.title}`"
                class="pointer-events-none absolute left-0 top-0 h-[160%] w-[160%] origin-top-left scale-[0.625] border-0"
              />
              <div
                v-else-if="item.render_url || item.html"
                class="flex h-full w-full items-center justify-center bg-gradient-to-br from-sky-50/90 via-white/60 to-emerald-50/90 text-[11px] text-gray-400 dark:from-dark-900 dark:via-dark-800/80 dark:to-dark-900 dark:text-dark-400"
              >
                准备预览…
              </div>
              <div
                v-else
                class="flex h-full w-full items-center justify-center text-xs text-gray-400"
              >
                点击加载动画
              </div>

              <!-- Hover play overlay -->
              <div
                class="pointer-events-none absolute inset-0 flex items-center justify-center bg-black/0 opacity-0 transition group-hover:bg-black/15 group-hover:opacity-100"
              >
                <span
                  class="inline-flex items-center gap-1 rounded-full bg-white/95 px-2.5 py-1 text-[11px] font-medium text-gray-800 shadow-sm dark:bg-dark-800/95 dark:text-white"
                >
                  点开看动画
                </span>
              </div>

              <!-- Duration chip -->
              <span
                v-if="item.duration_ms > 0"
                class="pointer-events-none absolute right-2 top-2 rounded-md bg-white/95 px-1.5 py-0.5 font-mono text-[10px] font-medium text-gray-700 shadow-xs dark:bg-dark-900/95 dark:text-dark-200"
              >
                {{ formatSeconds(item.duration_ms) }}
              </span>
            </div>

            <!-- Footer caption -->
            <div class="flex items-center justify-between gap-2 px-2.5 py-2">
              <span class="truncate text-xs text-gray-700 dark:text-dark-200">
                {{ item.title || '鹈鹕骑自行车' }} · {{ formatRelativeTime(item.created_at) }}
              </span>
            </div>
          </button>
        </div>
      </div>
    </div>

    <!-- Fullscreen Interactive Modal -->
    <Teleport to="body">
      <div
        v-if="activeItem"
        class="fixed inset-0 z-50 flex items-center justify-center bg-black/65 p-3 backdrop-blur-xs sm:p-6"
        @click.self="closeModal"
      >
        <div
          class="flex h-[88vh] w-full max-w-5xl flex-col overflow-hidden rounded-2xl border border-gray-200 bg-white shadow-2xl dark:border-dark-700 dark:bg-dark-900"
        >
          <!-- Modal Header -->
          <div class="flex flex-wrap items-center justify-between gap-2 border-b border-gray-200 px-4 py-3 dark:border-dark-700">
            <div class="flex flex-wrap items-center gap-2">
              <span class="rounded-md bg-primary-50 px-2 py-0.5 font-mono text-xs font-semibold text-primary-700 dark:bg-primary-950/60 dark:text-primary-300">
                {{ activeItem.model }}
              </span>
              <span class="text-sm font-semibold text-gray-900 dark:text-white">
                {{ activeItem.title || '鹈鹕骑自行车' }}
              </span>
              <span class="text-xs text-gray-500 dark:text-dark-400">
                {{ formatFullTime(activeItem.created_at) }}
              </span>
              <span
                v-if="activeItem.duration_ms > 0"
                class="rounded bg-gray-100 px-1.5 py-0.5 font-mono text-[11px] text-gray-600 dark:bg-dark-800 dark:text-dark-300"
              >
                首字 {{ formatSeconds(activeItem.first_token_ms) }} / 总耗时 {{ formatSeconds(activeItem.duration_ms) }}
              </span>
            </div>

            <div class="flex items-center gap-1.5">
              <button
                type="button"
                class="rounded-lg border border-gray-200 px-2 py-1 text-xs text-gray-600 transition hover:bg-gray-100 disabled:opacity-40 dark:border-dark-700 dark:text-dark-300 dark:hover:bg-dark-800"
                :disabled="activeFlatIndex <= 0"
                @click="stepActive(-1)"
              >
                上一份
              </button>
              <button
                type="button"
                class="rounded-lg border border-gray-200 px-2 py-1 text-xs text-gray-600 transition hover:bg-gray-100 disabled:opacity-40 dark:border-dark-700 dark:text-dark-300 dark:hover:bg-dark-800"
                :disabled="activeFlatIndex < 0 || activeFlatIndex >= flatItems.length - 1"
                @click="stepActive(1)"
              >
                下一份
              </button>
              <button
                type="button"
                class="rounded-lg border border-gray-200 px-2.5 py-1 text-xs text-gray-700 transition hover:bg-gray-100 dark:border-dark-700 dark:text-dark-200 dark:hover:bg-dark-800"
                @click="toggleSource"
              >
                {{ showSource ? '看动画' : '看源码' }}
              </button>
              <button
                type="button"
                class="rounded-lg border border-gray-200 px-2.5 py-1 text-xs text-gray-700 transition hover:bg-gray-100 dark:border-dark-700 dark:text-dark-200 dark:hover:bg-dark-800"
                @click="copyActiveHTML"
              >
                复制 HTML
              </button>
              <button
                type="button"
                class="ml-1 rounded-lg p-1 text-gray-500 transition hover:bg-gray-100 hover:text-gray-800 dark:text-dark-400 dark:hover:bg-dark-800 dark:hover:text-white"
                aria-label="关闭"
                @click="closeModal"
              >
                <svg class="h-5 w-5" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
                  <path stroke-linecap="round" stroke-linejoin="round" d="M6 18 18 6M6 6l12 12" />
                </svg>
              </button>
            </div>
          </div>

          <!-- Modal Body -->
          <div class="relative flex-1 overflow-hidden bg-sky-50/40 dark:bg-dark-950">
            <div v-if="modalLoading" class="flex h-full items-center justify-center text-sm text-gray-500">
              正在加载作品内容…
            </div>
            <pre
              v-else-if="showSource"
              class="h-full w-full overflow-auto bg-gray-950 p-4 font-mono text-xs leading-relaxed text-emerald-300"
            ><code>{{ activeHTML }}</code></pre>
            <iframe
              v-else
              :key="activeItem.id"
              :src="activeItem.render_url || undefined"
              :srcdoc="activeItem.render_url ? undefined : activeHTML"
              sandbox="allow-scripts"
              referrerpolicy="no-referrer"
              :title="`${activeItem.model} - ${activeItem.title}`"
              class="h-full w-full border-0 bg-white"
            />
          </div>
        </div>
      </div>
    </Teleport>
  </section>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useAuthStore } from '@/stores/auth'
import { useAppStore } from '@/stores/app'
import { extractApiErrorMessage } from '@/utils/apiError'
import {
  PELICAN_INTERVAL_OPTIONS,
  getPelicanShowcaseHTML,
  listPelicanShowcase,
  triggerPelicanShowcase,
  updatePelicanShowcaseSettings,
  type PelicanShowcaseItem,
  type PelicanShowcaseListResponse,
} from '@/api/admin/pelicanShowcase'

const authStore = useAuthStore()
const appStore = useAppStore()

const loading = ref(false)
const triggering = ref(false)
const savingInterval = ref(false)
const selectedTriggerModel = ref('')
const intervalOptions = PELICAN_INTERVAL_OPTIONS
const activeItem = ref<PelicanShowcaseItem | null>(null)
const activeHTML = ref('')
const modalLoading = ref(false)
const showSource = ref(false)
const nowTick = ref(Date.now())

const state = ref<PelicanShowcaseListResponse>({
  interval_minutes: 30,
  models: ['gpt-6.3-astra', 'gpt-6-astra'],
  next_model: 'gpt-6.3-astra',
  running: false,
  running_model: '',
  last_run_at: '',
  last_model: '',
  last_error: '',
  total_count: 0,
  groups: [],
})

const intervalShortLabel = computed(() => {
  const m = state.value.interval_minutes
  if (m === 0) return '暂停自动'
  if (m >= 60 && m % 60 === 0) return `每 ${m / 60} 小时`
  return `每 ${m} 分钟`
})

const scheduleSubtitle = computed(() => {
  if (state.value.interval_minutes === 0) {
    return authStore.isAdmin
      ? '自动创作已暂停，可随时切回定时或手动触发'
      : '不定期请模型现场写一个动画网页，原样展示，点开可看动画'
  }
  return `${intervalShortLabel.value}请模型现场写一个动画网页，原样展示，点开可看动画`
})

const visibleGroups = computed(() => state.value.groups || [])
const flatItems = computed(() =>
  visibleGroups.value.flatMap((g) => g.items || [])
)
const flatIndexMap = computed(() => {
  const map = new Map<string, number>()
  flatItems.value.forEach((it, idx) => map.set(it.id, idx))
  return map
})
const activeFlatIndex = computed(() => {
  if (!activeItem.value) return -1
  return flatItems.value.findIndex((it) => it.id === activeItem.value?.id)
})

const galleryRootRef = ref<HTMLElement | null>(null)
const galleryVisible = ref(false)
const mountedThumbBudget = ref(2)

let refreshTimer: number | null = null
let fastPollTimer: number | null = null
let tickTimer: number | null = null
let staggerTimer: number | null = null
let galleryObserver: IntersectionObserver | null = null

function shouldMountThumb(itemId: string): boolean {
  if (!galleryVisible.value) return false
  const idx = flatIndexMap.value.get(itemId)
  if (idx === undefined) return false
  return idx < mountedThumbBudget.value
}

function stopStaggerMount() {
  if (staggerTimer !== null) {
    window.clearInterval(staggerTimer)
    staggerTimer = null
  }
}

function startStaggerMount() {
  const total = flatItems.value.length
  if (!galleryVisible.value || total === 0) return
  if (mountedThumbBudget.value >= total) {
    stopStaggerMount()
    return
  }
  if (staggerTimer !== null) return
  staggerTimer = window.setInterval(() => {
    if (document.hidden) return
    mountedThumbBudget.value = Math.min(flatItems.value.length, mountedThumbBudget.value + 2)
    if (mountedThumbBudget.value >= flatItems.value.length) {
      stopStaggerMount()
    }
  }, 120)
}

watch(
  [galleryVisible, () => flatItems.value.length],
  ([visible, total]) => {
    if (visible && total > 0 && mountedThumbBudget.value < total) {
      startStaggerMount()
    }
  }
)

function previewRenderURL(item: PelicanShowcaseItem): string | undefined {
  if (!item.render_url) return undefined
  return item.render_url.includes('?') ? `${item.render_url}&preview=1` : `${item.render_url}?preview=1`
}

function groupsSignature(groups: PelicanShowcaseListResponse['groups']): string {
  return (groups || [])
    .map((g) => `${g.model}:${(g.items || []).map((it) => `${it.id}@${it.render_url || ''}`).join(',')}`)
    .join('|')
}

async function loadShowcase(silent = false) {
  if (!silent) loading.value = true
  try {
    const res = await listPelicanShowcase({ per_model: 5, include_html: false, asAdmin: authStore.isAdmin })
    const unchanged =
      state.value.groups.length > 0 &&
      groupsSignature(state.value.groups) === groupsSignature(res.groups)
    if (unchanged) {
      state.value.interval_minutes = res.interval_minutes
      state.value.models = res.models
      state.value.next_model = res.next_model
      state.value.running = res.running
      state.value.running_model = res.running_model
      state.value.last_run_at = res.last_run_at
      state.value.last_model = res.last_model
      state.value.last_error = res.last_error
      state.value.total_count = res.total_count
    } else {
      state.value = res
    }
    if (res.running) {
      startFastPoll()
    } else {
      stopFastPoll()
    }
  } catch (err: unknown) {
    if (!silent) {
      appStore.showError(extractApiErrorMessage(err, '加载测智作品失败'))
    }
  } finally {
    if (!silent) loading.value = false
  }
}

function startFastPoll() {
  if (fastPollTimer !== null) return
  fastPollTimer = window.setInterval(() => {
    if (!document.hidden) void loadShowcase(true)
  }, 10_000)
}

function stopFastPoll() {
  if (fastPollTimer !== null) {
    window.clearInterval(fastPollTimer)
    fastPollTimer = null
  }
}

async function handleTrigger() {
  if (triggering.value || state.value.running) return
  triggering.value = true
  try {
    const res = await triggerPelicanShowcase(selectedTriggerModel.value)
    if (res.already_running) {
      appStore.showInfo(`已有测智任务在运行（${res.running_model || '请稍候'}）`)
    } else {
      appStore.showSuccess(`已触发测智：${res.model === 'all' ? `全部 ${state.value.models.length} 个模型` : res.model || state.value.next_model}，约 2–6 分钟出图`)
      state.value.running = true
      state.value.running_model = res.model || state.value.next_model
    }
    startFastPoll()
    window.setTimeout(() => void loadShowcase(true), 2000)
  } catch (err: unknown) {
    appStore.showError(extractApiErrorMessage(err, '触发测智失败'))
  } finally {
    triggering.value = false
  }
}

async function handleIntervalChange(event: Event) {
  const select = event.target as HTMLSelectElement
  const nextInterval = Number(select.value)
  const prevInterval = state.value.interval_minutes
  if (!Number.isFinite(nextInterval) || nextInterval === prevInterval) return
  savingInterval.value = true
  try {
    const res = await updatePelicanShowcaseSettings(nextInterval)
    state.value.interval_minutes = res.interval_minutes
    const label = intervalOptions.find((o) => o.value === res.interval_minutes)?.label || `${res.interval_minutes} 分钟`
    appStore.showSuccess(
      res.interval_minutes === 0
        ? '已暂停自动创作（仍可手动点击「立即测一次」）'
        : `已切换为${label}自动创作`
    )
  } catch (err: unknown) {
    select.value = String(prevInterval)
    appStore.showError(extractApiErrorMessage(err, '更新自动创作频率失败'))
  } finally {
    savingInterval.value = false
  }
}

async function ensureActiveHTML(): Promise<string> {
  const item = activeItem.value
  if (!item) return ''
  if (activeHTML.value) return activeHTML.value
  if (item.html) {
    activeHTML.value = item.html
    return item.html
  }
  modalLoading.value = true
  try {
    const res = await getPelicanShowcaseHTML(item.id, authStore.isAdmin)
    activeHTML.value = res.html
    item.html = res.html
    return res.html
  } catch (err: unknown) {
    appStore.showError(extractApiErrorMessage(err, '加载作品 HTML 失败'))
    return ''
  } finally {
    modalLoading.value = false
  }
}

async function openModal(item: PelicanShowcaseItem) {
  activeItem.value = item
  showSource.value = false
  activeHTML.value = item.html || ''
  modalLoading.value = false
  if (!item.render_url && !item.html) {
    await ensureActiveHTML()
  }
}

async function toggleSource() {
  if (!showSource.value) {
    showSource.value = true
    await ensureActiveHTML()
  } else {
    showSource.value = false
  }
}

function closeModal() {
  activeItem.value = null
  activeHTML.value = ''
  showSource.value = false
}

function stepActive(delta: number) {
  const nextIdx = activeFlatIndex.value + delta
  if (nextIdx < 0 || nextIdx >= flatItems.value.length) return
  void openModal(flatItems.value[nextIdx])
}

async function copyActiveHTML() {
  const html = await ensureActiveHTML()
  if (!html) return
  try {
    await navigator.clipboard.writeText(html)
    appStore.showSuccess('已复制完整 HTML 源码')
  } catch {
    appStore.showError('复制失败，请手动在「看源码」视图复制')
  }
}

function formatSeconds(ms: number): string {
  if (!ms || ms <= 0) return '-'
  if (ms < 1000) return `${ms}ms`
  return `${(ms / 1000).toFixed(1)}s`
}

function formatRelativeTime(iso: string): string {
  if (!iso) return ''
  const ts = Date.parse(iso)
  if (Number.isNaN(ts)) return iso
  const diffSec = Math.max(0, Math.floor((nowTick.value - ts) / 1000))
  if (diffSec < 60) return '刚刚'
  const diffMin = Math.floor(diffSec / 60)
  if (diffMin < 60) return `${diffMin} 分钟前`
  const diffHour = Math.floor(diffMin / 60)
  if (diffHour < 24) return `${diffHour} 小时前`
  return `${Math.floor(diffHour / 24)} 天前`
}

function formatFullTime(iso: string): string {
  if (!iso) return ''
  const d = new Date(iso)
  if (Number.isNaN(d.getTime())) return iso
  return d.toLocaleString('zh-CN', { hour12: false })
}

function handleKeydown(e: KeyboardEvent) {
  if (!activeItem.value) return
  if (e.key === 'Escape') closeModal()
  else if (e.key === 'ArrowLeft') stepActive(-1)
  else if (e.key === 'ArrowRight') stepActive(1)
}

onMounted(() => {
  if (typeof IntersectionObserver !== 'undefined' && galleryRootRef.value) {
    galleryObserver = new IntersectionObserver(
      (entries) => {
        if (entries.some((entry) => entry.isIntersecting)) {
          galleryVisible.value = true
          startStaggerMount()
          galleryObserver?.disconnect()
          galleryObserver = null
        }
      },
      { rootMargin: '320px 0px' }
    )
    galleryObserver.observe(galleryRootRef.value)
  } else {
    galleryVisible.value = true
  }
  void loadShowcase(false)
  refreshTimer = window.setInterval(() => {
    if (!document.hidden) void loadShowcase(true)
  }, 60_000)
  tickTimer = window.setInterval(() => {
    if (!document.hidden) nowTick.value = Date.now()
  }, 30_000)
  window.addEventListener('keydown', handleKeydown)
})

onBeforeUnmount(() => {
  if (refreshTimer !== null) window.clearInterval(refreshTimer)
  if (tickTimer !== null) window.clearInterval(tickTimer)
  stopStaggerMount()
  stopFastPoll()
  galleryObserver?.disconnect()
  galleryObserver = null
  window.removeEventListener('keydown', handleKeydown)
})
</script>
