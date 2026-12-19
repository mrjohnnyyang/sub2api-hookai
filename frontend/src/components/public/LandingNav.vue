<template>
  <header
    class="sticky top-0 z-50 border-b border-gray-200/80 bg-white/90 shadow-sm shadow-gray-900/5 backdrop-blur-md dark:border-dark-800/80 dark:bg-dark-950/90"
  >
    <nav class="mx-auto flex min-h-16 max-w-7xl items-center gap-3 px-4 sm:px-6 lg:px-8">
      <RouterLink to="/home" class="flex min-w-0 shrink-0 items-center gap-3">
        <span
          class="flex h-9 w-9 items-center justify-center overflow-hidden rounded-lg bg-white shadow-sm ring-1 ring-gray-200 dark:bg-dark-900 dark:ring-dark-700"
        >
          <img :src="siteLogo || '/logo.png'" alt="Logo" class="h-full w-full object-contain" />
        </span>
        <span class="truncate text-lg font-extrabold text-primary-700 dark:text-primary-300">
          {{ siteName }}
        </span>
      </RouterLink>

      <div class="hidden min-w-0 flex-1 items-center justify-center gap-1 lg:flex">
        <RouterLink
          v-for="item in navItems"
          :key="item.to"
          :to="item.to"
          class="whitespace-nowrap border-b-2 px-3 py-5 text-sm font-bold transition-colors"
          :class="isActive(item)
            ? 'border-primary-600 text-primary-700 dark:border-primary-300 dark:text-primary-300'
            : 'border-transparent text-gray-700 hover:text-primary-700 dark:text-dark-200 dark:hover:text-primary-300'"
        >
          {{ t(item.labelKey) }}
        </RouterLink>
      </div>

      <div class="ml-auto flex shrink-0 items-center gap-2">
        <div
          class="hidden items-center gap-2 rounded-full border border-gray-200 bg-gray-50 px-3 py-2 text-xs font-bold text-gray-500 dark:border-dark-800 dark:bg-dark-900 dark:text-dark-300 xl:flex"
        >
          <Icon name="sync" size="sm" />
          <span>{{ t('home.nav.exchangeRate') }}</span>
        </div>

        <LocaleSwitcher />

        <button
          type="button"
          @click="toggleTheme"
          class="flex h-9 w-9 items-center justify-center rounded-lg text-gray-500 transition-colors hover:bg-gray-100 hover:text-gray-800 dark:text-dark-300 dark:hover:bg-dark-800 dark:hover:text-white"
          :title="isDark ? t('home.switchToLight') : t('home.switchToDark')"
        >
          <Icon v-if="isDark" name="sun" size="sm" />
          <Icon v-else name="moon" size="sm" />
        </button>

        <RouterLink
          v-if="isAuthenticated"
          :to="dashboardPath"
          class="hidden rounded-lg bg-gray-950 px-4 py-2 text-sm font-bold text-white transition-colors hover:bg-gray-800 dark:bg-white dark:text-gray-950 dark:hover:bg-gray-100 sm:inline-flex"
        >
          {{ t('home.dashboard') }}
        </RouterLink>
        <div v-else class="flex items-center gap-2">
          <RouterLink
            to="/login"
            class="hidden rounded-lg px-3 py-2 text-sm font-bold text-gray-700 transition-colors hover:bg-gray-100 hover:text-gray-950 dark:text-dark-200 dark:hover:bg-dark-800 dark:hover:text-white sm:inline-flex"
          >
            {{ t('home.login') }}
          </RouterLink>
          <RouterLink
            to="/register"
            class="rounded-lg bg-primary-600 px-4 py-2 text-sm font-bold text-white shadow-lg shadow-primary-500/20 transition-colors hover:bg-primary-700"
          >
            {{ t('home.nav.signup') }}
          </RouterLink>
        </div>
      </div>
    </nav>

    <div class="border-t border-gray-100 px-2 py-2 dark:border-dark-800 lg:hidden">
      <div class="flex gap-2 overflow-x-auto">
        <RouterLink
          v-for="item in navItems"
          :key="item.to"
          :to="item.to"
          class="shrink-0 rounded-lg px-3 py-2 text-sm font-bold"
          :class="isActive(item)
            ? 'bg-primary-50 text-primary-700 dark:bg-primary-950/40 dark:text-primary-300'
            : 'text-gray-600 dark:text-dark-300'"
        >
          {{ t(item.labelKey) }}
        </RouterLink>
      </div>
    </div>
  </header>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useRoute } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { useAppStore, useAuthStore } from '@/stores'
import LocaleSwitcher from '@/components/common/LocaleSwitcher.vue'
import Icon from '@/components/icons/Icon.vue'

const { t } = useI18n()
const route = useRoute()
const appStore = useAppStore()
const authStore = useAuthStore()

const siteName = computed(() => appStore.cachedPublicSettings?.site_name || appStore.siteName || '芋圆 AI')
const siteLogo = computed(() => appStore.cachedPublicSettings?.site_logo || appStore.siteLogo || '')
const isAuthenticated = computed(() => authStore.isAuthenticated)
const dashboardPath = computed(() => authStore.isAdmin ? '/admin/dashboard' : '/dashboard')
const isDark = ref(document.documentElement.classList.contains('dark'))

const allNavItems = [
  { to: '/home', labelKey: 'home.nav.features', match: ['/home', '/'] },
  { to: '/pricing', labelKey: 'home.nav.pricing', match: ['/pricing'] },
  { to: '/model-hub', labelKey: 'home.nav.models', match: ['/model-hub'] },
  { to: '/docs', labelKey: 'home.nav.docs', match: ['/docs'] },
  { to: '/community', labelKey: 'home.nav.community', match: ['/community'] },
  { to: '/status', labelKey: 'home.nav.status', match: ['/status'] }
] as const

const navItems = computed(() =>
  allNavItems.filter(item => item.to !== '/status' || authStore.isAdmin)
)

function isActive(item: (typeof allNavItems)[number]) {
  return item.match.some(path => route.path === path || route.path.startsWith(`${path}/`))
}

function toggleTheme() {
  isDark.value = !isDark.value
  document.documentElement.classList.toggle('dark', isDark.value)
  localStorage.setItem('theme', isDark.value ? 'dark' : 'light')
}

function initTheme() {
  const savedTheme = localStorage.getItem('theme')
  if (
    savedTheme === 'dark' ||
    (!savedTheme && window.matchMedia('(prefers-color-scheme: dark)').matches)
  ) {
    isDark.value = true
    document.documentElement.classList.add('dark')
  }
}

onMounted(() => {
  initTheme()
  authStore.checkAuth()
  if (!appStore.publicSettingsLoaded) {
    appStore.fetchPublicSettings()
  }
})
</script>
