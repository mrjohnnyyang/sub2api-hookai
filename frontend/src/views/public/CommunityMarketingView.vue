<template>
  <div class="min-h-screen bg-gray-50 text-gray-950 dark:bg-dark-950 dark:text-white">
    <LandingNav />
    <main class="px-4 py-16 sm:px-6 lg:px-8">
      <div class="mx-auto max-w-7xl">
        <div class="mx-auto max-w-3xl text-center">
          <p class="text-sm font-extrabold uppercase tracking-[0.22em] text-primary-600 dark:text-primary-300">
            {{ t('home.nav.community') }}
          </p>
          <h1 class="mt-4 text-4xl font-black tracking-normal text-gray-950 dark:text-white md:text-6xl">
            {{ t('home.community.title') }}
          </h1>
          <p class="mt-6 text-lg font-semibold leading-8 text-gray-600 dark:text-dark-300">
            {{ t('home.community.description') }}
          </p>
        </div>

        <div class="mt-12 grid gap-5 md:grid-cols-3">
          <div v-for="item in communityCards" :key="item.key" class="rounded-2xl border border-gray-200 bg-white p-7 shadow-sm dark:border-dark-800 dark:bg-dark-900">
            <div class="mb-5 flex h-12 w-12 items-center justify-center rounded-xl bg-primary-50 text-primary-600 dark:bg-primary-950/50 dark:text-primary-300">
              <Icon :name="item.icon" size="lg" :stroke-width="1.8" />
            </div>
            <h2 class="text-xl font-black text-gray-950 dark:text-white">{{ t(item.titleKey) }}</h2>
            <p class="mt-3 text-sm leading-7 text-gray-600 dark:text-dark-300">{{ t(item.descKey) }}</p>
          </div>
        </div>
      </div>
    </main>
    <LandingFooter />
  </div>
</template>

<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import LandingNav from '@/components/public/LandingNav.vue'
import LandingFooter from '@/components/public/LandingFooter.vue'
import Icon from '@/components/icons/Icon.vue'

const { t } = useI18n()

const communityCards = [
  { key: 'announcements', icon: 'bell', titleKey: 'home.community.items.announcements.title', descKey: 'home.community.items.announcements.desc' },
  { key: 'support', icon: 'chat', titleKey: 'home.community.items.support.title', descKey: 'home.community.items.support.desc' },
  { key: 'exchange', icon: 'users', titleKey: 'home.community.items.exchange.title', descKey: 'home.community.items.exchange.desc' }
] as const
</script>
