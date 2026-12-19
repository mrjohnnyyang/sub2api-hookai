<template>
  <footer class="border-t border-gray-200 bg-white px-4 py-10 dark:border-dark-800 dark:bg-dark-950 sm:px-6 lg:px-8">
    <div class="mx-auto flex max-w-7xl flex-col gap-7 md:flex-row md:items-center md:justify-between">
      <div>
        <RouterLink to="/home" class="flex items-center gap-3">
          <span
            class="flex h-9 w-9 items-center justify-center overflow-hidden rounded-lg bg-white shadow-sm ring-1 ring-gray-200 dark:bg-dark-900 dark:ring-dark-700"
          >
            <img :src="siteLogo || '/logo.png'" alt="Logo" class="h-full w-full object-contain" />
          </span>
          <span class="text-lg font-extrabold text-gray-950 dark:text-white">{{ siteName }}</span>
        </RouterLink>
        <p class="mt-3 max-w-xl text-sm leading-6 text-gray-500 dark:text-dark-400">
          {{ t('home.footer.description') }}
        </p>
      </div>

      <div class="flex flex-wrap gap-4 text-sm font-bold text-gray-500 dark:text-dark-400">
        <RouterLink to="/home" class="hover:text-primary-600 dark:hover:text-primary-300">{{ t('home.nav.features') }}</RouterLink>
        <RouterLink to="/pricing" class="hover:text-primary-600 dark:hover:text-primary-300">{{ t('home.nav.pricing') }}</RouterLink>
        <RouterLink to="/model-hub" class="hover:text-primary-600 dark:hover:text-primary-300">{{ t('home.nav.models') }}</RouterLink>
        <RouterLink to="/docs" class="hover:text-primary-600 dark:hover:text-primary-300">{{ t('home.nav.docs') }}</RouterLink>
        <RouterLink to="/key-usage" class="hover:text-primary-600 dark:hover:text-primary-300">{{ t('home.nav.keyInspect') }}</RouterLink>
      </div>
    </div>
    <p class="mx-auto mt-8 max-w-7xl text-sm text-gray-400 dark:text-dark-500">
      &copy; {{ currentYear }} {{ siteName }}. {{ t('home.footer.allRightsReserved') }}
    </p>
  </footer>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { useAppStore } from '@/stores'

const { t } = useI18n()
const appStore = useAppStore()

const siteName = computed(() => appStore.cachedPublicSettings?.site_name || appStore.siteName || '芋圆 AI')
const siteLogo = computed(() => appStore.cachedPublicSettings?.site_logo || appStore.siteLogo || '')
const currentYear = computed(() => new Date().getFullYear())
</script>
