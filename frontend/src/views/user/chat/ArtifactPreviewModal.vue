<template>
  <Teleport to="body">
    <div
      v-if="open"
      class="fixed inset-0 z-50 flex items-center justify-center bg-black/75 p-2 backdrop-blur-sm sm:p-5"
      @click.self="$emit('close')"
    >
      <div class="flex h-[90vh] w-full max-w-6xl flex-col overflow-hidden rounded-2xl border border-gray-200 bg-white shadow-2xl dark:border-dark-700 dark:bg-dark-900">
        <!-- Header -->
        <div class="flex flex-wrap items-center justify-between gap-2 border-b border-gray-200 bg-gray-50 px-4 py-2.5 dark:border-dark-800 dark:bg-dark-800/80">
          <div class="flex items-center gap-2">
            <span class="rounded-md bg-primary-100 px-2 py-0.5 font-mono text-[11px] font-semibold uppercase text-primary-700 dark:bg-primary-900/40 dark:text-primary-300">
              {{ langLabel }}
            </span>
            <span class="text-sm font-semibold text-gray-900 dark:text-white">实时沙盒预览</span>
          </div>

          <div class="flex flex-wrap items-center gap-1.5">
            <!-- Viewport switcher for HTML -->
            <div
              v-if="isHtml"
              class="inline-flex rounded-lg border border-gray-200 bg-white p-0.5 text-xs dark:border-dark-700 dark:bg-dark-900"
            >
              <button
                type="button"
                @click="viewport = 'desktop'"
                class="rounded-md px-2 py-1 transition"
                :class="viewport === 'desktop' ? 'bg-primary-600 text-white' : 'text-gray-600 hover:text-gray-900 dark:text-dark-300'"
              >
                桌面端
              </button>
              <button
                type="button"
                @click="viewport = 'mobile'"
                class="rounded-md px-2 py-1 transition"
                :class="viewport === 'mobile' ? 'bg-primary-600 text-white' : 'text-gray-600 hover:text-gray-900 dark:text-dark-300'"
              >
                手机端
              </button>
            </div>

            <!-- Background switcher for SVG / Mermaid -->
            <div
              v-if="isSvg || isMermaid"
              class="inline-flex rounded-lg border border-gray-200 bg-white p-0.5 text-xs dark:border-dark-700 dark:bg-dark-900"
            >
              <button
                type="button"
                @click="canvasBg = 'light'"
                class="rounded-md px-2 py-1 transition"
                :class="canvasBg === 'light' ? 'bg-primary-600 text-white' : 'text-gray-600 dark:text-dark-300'"
              >
                浅底
              </button>
              <button
                type="button"
                @click="canvasBg = 'dark'"
                class="rounded-md px-2 py-1 transition"
                :class="canvasBg === 'dark' ? 'bg-primary-600 text-white' : 'text-gray-600 dark:text-dark-300'"
              >
                深底
              </button>
            </div>

            <!-- Zoom for Mermaid -->
            <div
              v-if="isMermaid"
              class="inline-flex items-center gap-1 rounded-lg border border-gray-200 bg-white px-1.5 py-0.5 text-xs dark:border-dark-700 dark:bg-dark-900"
            >
              <button type="button" @click="zoom = Math.max(0.5, +(zoom - 0.2).toFixed(1))" class="px-1 text-gray-600 hover:text-gray-900 dark:text-dark-300">-</button>
              <span class="min-w-[42px] text-center font-mono text-[11px] text-gray-600 dark:text-dark-300">{{ Math.round(zoom * 100) }}%</span>
              <button type="button" @click="zoom = Math.min(2.5, +(zoom + 0.2).toFixed(1))" class="px-1 text-gray-600 hover:text-gray-900 dark:text-dark-300">+</button>
            </div>

            <button
              v-if="isHtml || isSvg"
              type="button"
              @click="reloadKey++"
              class="rounded-lg border border-gray-200 bg-white px-2.5 py-1 text-xs font-medium text-gray-600 transition hover:bg-gray-100 dark:border-dark-700 dark:bg-dark-800 dark:text-dark-200"
            >
              重新运行
            </button>

            <button
              type="button"
              @click="copySource"
              class="rounded-lg border border-gray-200 bg-white px-2.5 py-1 text-xs font-medium text-gray-600 transition hover:bg-gray-100 dark:border-dark-700 dark:bg-dark-800 dark:text-dark-200"
            >
              {{ copied ? '已复制' : '复制源码' }}
            </button>

            <button
              type="button"
              @click="downloadArtifact"
              class="rounded-lg bg-primary-600 px-3 py-1 text-xs font-medium text-white transition hover:bg-primary-700"
            >
              下载 {{ downloadExt }}
            </button>

            <button
              type="button"
              @click="$emit('close')"
              class="rounded-lg border border-gray-200 bg-white px-2.5 py-1 text-xs font-medium text-gray-600 transition hover:bg-gray-100 dark:border-dark-700 dark:bg-dark-800 dark:text-dark-200"
            >
              关闭
            </button>
          </div>
        </div>

        <!-- Stage -->
        <div
          class="flex min-h-0 flex-1 items-center justify-center overflow-auto p-3 sm:p-5"
          :class="stageBgClass"
        >
          <!-- Sandboxed HTML / SVG iframe (no allow-same-origin to prevent XSS) -->
          <iframe
            v-if="isHtml || isSvg"
            :key="`${reloadKey}-${canvasBg}`"
            :srcdoc="iframeSrcDoc"
            sandbox="allow-scripts allow-forms allow-modals allow-pointer-lock"
            referrerpolicy="no-referrer"
            class="h-full rounded-xl border border-gray-200 bg-white shadow-lg transition-all dark:border-dark-700"
            :class="viewport === 'mobile' && isHtml ? 'w-[390px] max-w-full' : 'w-full'"
          />

          <!-- Mermaid live SVG stage -->
          <div v-else-if="isMermaid" class="flex h-full w-full items-center justify-center overflow-auto">
            <div v-if="mermaidError" class="max-w-lg rounded-xl border border-red-200 bg-red-50 p-4 text-xs text-red-700 dark:border-red-900/50 dark:bg-red-950/50 dark:text-red-300">
              <div class="font-semibold">Mermaid 渲染失败</div>
              <pre class="mt-2 whitespace-pre-wrap font-mono text-[11px]">{{ mermaidError }}</pre>
            </div>
            <div
              v-else-if="mermaidSvg"
              class="origin-center transition-transform"
              :style="{ transform: `scale(${zoom})` }"
              v-html="mermaidSvg"
            />
            <div v-else class="text-xs text-gray-400">正在渲染 Mermaid 图表…</div>
          </div>
        </div>
      </div>
    </div>
  </Teleport>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue'

const props = defineProps<{
  open: boolean
  lang: string
  code: string
}>()

defineEmits<{
  (e: 'close'): void
}>()

const viewport = ref<'desktop' | 'mobile'>('desktop')
const canvasBg = ref<'light' | 'dark'>('light')
const zoom = ref(1)
const reloadKey = ref(0)
const copied = ref(false)
const mermaidSvg = ref('')
const mermaidError = ref('')

const normLang = computed(() => (props.lang || '').toLowerCase())
const isHtml = computed(() => normLang.value === 'html' || normLang.value === 'htm')
const isSvg = computed(() => normLang.value === 'svg')
const isMermaid = computed(() => normLang.value === 'mermaid')

const langLabel = computed(() => {
  if (isHtml.value) return 'HTML'
  if (isSvg.value) return 'SVG'
  if (isMermaid.value) return 'MERMAID'
  return normLang.value.toUpperCase() || 'PREVIEW'
})

const downloadExt = computed(() => {
  if (isHtml.value) return '.html'
  return '.svg'
})

const stageBgClass = computed(() => {
  if (isHtml.value) return 'bg-gray-100 dark:bg-dark-950'
  return canvasBg.value === 'dark' ? 'bg-[#0f172a]' : 'bg-gray-50'
})

const iframeSrcDoc = computed(() => {
  if (isSvg.value) {
    const bg = canvasBg.value === 'dark' ? '#0f172a' : '#ffffff'
    return `<!doctype html><html><head><meta charset="utf-8"><style>html,body{margin:0;height:100%;background:${bg};display:flex;align-items:center;justify-content:center;overflow:auto;padding:16px;box-sizing:border-box}svg{max-width:100%;max-height:100%;height:auto}</style></head><body>${props.code}</body></html>`
  }
  const raw = props.code.trim()
  if (/<!doctype|<html[\s>]/i.test(raw)) {
    return raw
  }
  return `<!doctype html><html><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><style>body{margin:0;padding:16px;font-family:system-ui,-apple-system,sans-serif}</style></head><body>${raw}</body></html>`
})

async function renderMermaidModal() {
  if (!props.open || !isMermaid.value) return
  mermaidSvg.value = ''
  mermaidError.value = ''
  try {
    const mermaid = (await import('mermaid')).default
    mermaid.initialize({
      startOnLoad: false,
      securityLevel: 'strict',
      theme: canvasBg.value === 'dark' ? 'dark' : 'default',
    })
    const { svg } = await mermaid.render(`mmd-modal-${Date.now()}`, props.code.trim())
    mermaidSvg.value = svg
  } catch (err) {
    mermaidError.value = err instanceof Error ? err.message : 'Mermaid 语法解析失败'
  }
}

watch(
  () => [props.open, props.code, props.lang, canvasBg.value],
  () => {
    zoom.value = 1
    if (props.open && isMermaid.value) {
      void renderMermaidModal()
    }
  },
  { immediate: true }
)

async function copySource() {
  try {
    await navigator.clipboard.writeText(props.code)
    copied.value = true
    setTimeout(() => {
      copied.value = false
    }, 1500)
  } catch {
    // ignore clipboard errors
  }
}

function downloadArtifact() {
  const content = isMermaid.value ? mermaidSvg.value : props.code
  if (!content) return
  const mime = isHtml.value ? 'text/html;charset=utf-8' : 'image/svg+xml;charset=utf-8'
  const blob = new Blob([content], { type: mime })
  const url = URL.createObjectURL(blob)
  const a = document.createElement('a')
  a.href = url
  a.download = `hookai-preview-${Date.now()}${downloadExt.value}`
  a.click()
  setTimeout(() => URL.revokeObjectURL(url), 1000)
}
</script>
