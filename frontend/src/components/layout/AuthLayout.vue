<template>
  <div class="relative min-h-screen overflow-x-hidden bg-[#f7f9fb] px-4 py-3 text-gray-900 dark:bg-dark-950 dark:text-white sm:px-6 lg:px-8">
    <div class="absolute right-4 top-4 z-20 rounded-lg border border-gray-200 bg-white/85 shadow-sm backdrop-blur dark:border-dark-700 dark:bg-dark-900/85 sm:right-6 lg:right-8">
      <LocaleSwitcher />
    </div>

    <div class="pointer-events-none absolute right-[9%] top-[10%] hidden h-56 w-56 rounded-full bg-primary-500/10 blur-3xl dark:bg-primary-400/10 lg:block"></div>
    <div class="pointer-events-none absolute bottom-[8%] left-[44%] hidden h-64 w-64 rounded-full bg-cyan-400/10 blur-3xl dark:bg-cyan-400/10 lg:block"></div>

    <div class="mx-auto grid min-h-[calc(100vh-1.5rem)] w-full max-w-[1360px] items-center gap-10 lg:grid-cols-[minmax(500px,1fr)_minmax(500px,520px)] xl:grid-cols-[minmax(600px,1fr)_minmax(500px,520px)] xl:gap-16">
      <aside class="hidden max-h-[calc(100vh-1.5rem)] min-h-[560px] flex-col justify-center overflow-hidden border-r border-gray-200 pr-8 dark:border-dark-800 lg:flex xl:pr-12">
        <div class="max-w-2xl">
          <div class="flex items-center gap-3">
            <span class="flex h-12 w-12 items-center justify-center overflow-hidden rounded-xl bg-white shadow-sm ring-1 ring-gray-200 dark:bg-dark-900 dark:ring-dark-700">
              <img :src="siteLogo || '/logo.png'" alt="Logo" class="h-full w-full object-contain" />
            </span>
            <div class="min-w-0">
              <p class="text-2xl font-extrabold leading-none tracking-normal text-gray-950 dark:text-white">
                {{ siteName }}
              </p>
              <p class="mt-1 text-sm font-semibold text-primary-600 dark:text-primary-300">
                AI Coding Gateway
              </p>
            </div>
          </div>

          <div class="mt-12 xl:mt-14">
            <h1 class="text-4xl font-black tracking-normal text-gray-950 dark:text-white xl:text-5xl">
              <span class="block">Claude / OpenAI / Codex</span>
              <span class="mt-3 block text-primary-600 dark:text-primary-300 xl:mt-4">满血 API 中转</span>
            </h1>
            <p class="mt-6 max-w-xl text-base font-semibold leading-7 text-gray-600 dark:text-dark-300 xl:text-lg xl:leading-8">
              为 Claude Code、Codex、Cursor、Windsurf 等 Coding Agent 提供统一入口，兼容 Anthropic 与 OpenAI
              协议，保留流式响应、工具调用和多模型路由能力。
            </p>
          </div>

          <div class="mt-10 space-y-5 xl:mt-12">
            <div
              v-for="feature in features"
              :key="feature.title"
              class="flex items-start gap-4 xl:gap-5"
            >
              <span
                class="flex h-11 w-11 flex-shrink-0 items-center justify-center rounded-xl text-white shadow-sm xl:h-12 xl:w-12"
                :class="[feature.iconBoxClass, feature.shadowClass]"
              >
                <Icon :name="feature.icon" size="lg" :stroke-width="2.2" />
              </span>
              <div class="min-w-0">
                <h2 class="text-base font-extrabold leading-tight text-gray-950 dark:text-white xl:text-lg">
                  {{ feature.title }}
                </h2>
                <p class="mt-1.5 text-sm font-semibold leading-6 text-gray-600 dark:text-dark-300">
                  {{ feature.description }}
                </p>
              </div>
            </div>
          </div>
        </div>
      </aside>

      <main class="auth-panel-v2 mx-auto w-full max-w-[520px] lg:py-10">
        <div class="mb-5 text-center lg:hidden">
          <span class="mb-4 inline-flex h-14 w-14 items-center justify-center overflow-hidden rounded-lg bg-white shadow-sm ring-1 ring-gray-200 dark:bg-dark-900 dark:ring-dark-700">
            <img :src="siteLogo || '/logo.png'" alt="Logo" class="h-full w-full object-contain" />
          </span>
          <h1 class="text-2xl font-bold tracking-normal text-gray-950 dark:text-white">
            {{ siteName }}
          </h1>
        </div>

        <div class="min-h-[640px] rounded-[24px] border border-gray-200/90 bg-white/90 px-7 py-8 shadow-[0_22px_70px_rgba(15,23,42,0.12)] backdrop-blur-md dark:border-dark-700/90 dark:bg-dark-900/90 sm:px-9 sm:py-10 lg:flex lg:flex-col lg:justify-center">
          <slot />
        </div>

        <div class="mt-4 text-center text-sm">
          <slot name="footer" />
        </div>

        <div class="mt-5 text-center text-xs text-gray-400 dark:text-dark-500 lg:hidden">
          &copy; {{ currentYear }} {{ siteName }}. All rights reserved.
        </div>
      </main>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted } from 'vue'
import { useAppStore } from '@/stores'
import Icon from '@/components/icons/Icon.vue'
import LocaleSwitcher from '@/components/common/LocaleSwitcher.vue'
import { sanitizeUrl } from '@/utils/url'

const appStore = useAppStore()

type FeatureIcon = 'grid' | 'terminal' | 'server'

const siteName = computed(() => appStore.cachedPublicSettings?.site_name || appStore.siteName || '芋圆 AI')
const siteLogo = computed(() =>
  sanitizeUrl(appStore.cachedPublicSettings?.site_logo || appStore.siteLogo || '', {
    allowRelative: true,
    allowDataUrl: true
  })
)
const features: Array<{
  icon: FeatureIcon
  title: string
  description: string
  iconBoxClass: string
  shadowClass: string
}> = [
  {
    icon: 'grid',
    title: '双协议原生',
    description: '同时支持 Anthropic Messages 与 OpenAI Chat / Responses，减少工具切换成本',
    iconBoxClass: 'bg-primary-600',
    shadowClass: 'shadow-primary-600/25'
  },
  {
    icon: 'terminal',
    title: 'Agent 直连',
    description: '改 Base URL 即可接入 Claude Code、Codex、Cursor、Windsurf 等开发工具',
    iconBoxClass: 'bg-cyan-600',
    shadowClass: 'shadow-cyan-600/25'
  },
  {
    icon: 'server',
    title: '稳定路由调度',
    description: '多通道自动故障转移，稳定透传 Streaming、Tool Use 与高级模型能力',
    iconBoxClass: 'bg-slate-700',
    shadowClass: 'shadow-slate-700/20'
  }
]

const currentYear = computed(() => new Date().getFullYear())

onMounted(() => {
  appStore.fetchPublicSettings()
})
</script>
