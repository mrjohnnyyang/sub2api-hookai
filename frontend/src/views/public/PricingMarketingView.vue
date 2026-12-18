<template>
  <div class="min-h-screen bg-gray-50 text-gray-950 dark:bg-dark-950 dark:text-white">
    <LandingNav />
    <main>
      <section class="px-4 py-16 sm:px-6 lg:px-8">
        <div class="mx-auto max-w-7xl">
          <div class="mx-auto max-w-3xl text-center">
            <p class="text-sm font-extrabold uppercase tracking-[0.22em] text-primary-600 dark:text-primary-300">
              {{ t('home.nav.pricing') }}
            </p>
            <h1 class="mt-4 text-4xl font-black tracking-normal text-gray-950 dark:text-white md:text-6xl">
              {{ t('home.advantage.title') }}
            </h1>
            <p class="mt-6 text-lg font-semibold leading-8 text-gray-600 dark:text-dark-300">
              {{ t('home.advantage.description') }}
            </p>
          </div>

          <div class="mt-12 grid gap-5 lg:grid-cols-3">
            <div
              v-for="card in advantageCards"
              :key="card.key"
              class="overflow-hidden rounded-2xl border border-gray-200 bg-white shadow-sm dark:border-dark-800 dark:bg-dark-900"
            >
              <div class="border-b border-gray-100 p-6 dark:border-dark-800">
                <div class="mb-4 flex items-center justify-between gap-3">
                  <span class="rounded-full bg-primary-50 px-3 py-1 text-xs font-bold text-primary-700 dark:bg-primary-950/50 dark:text-primary-300">
                    {{ t(card.badgeKey) }}
                  </span>
                  <Icon :name="card.icon" size="lg" class="text-primary-500" :stroke-width="1.8" />
                </div>
                <h2 class="text-xl font-black text-gray-950 dark:text-white">{{ t(card.titleKey) }}</h2>
                <p class="mt-3 text-sm leading-7 text-gray-600 dark:text-dark-300">{{ t(card.descKey) }}</p>
              </div>
              <div class="space-y-3 p-6">
                <div
                  v-for="pointKey in card.pointKeys"
                  :key="pointKey"
                  class="flex items-start gap-3 text-sm leading-6 text-gray-600 dark:text-dark-300"
                >
                  <Icon name="checkCircle" size="sm" class="mt-0.5 shrink-0 text-primary-500" :stroke-width="2" />
                  <span>{{ t(pointKey) }}</span>
                </div>
              </div>
            </div>
          </div>

          <div class="mt-12 overflow-hidden rounded-2xl border border-gray-200 bg-white shadow-sm dark:border-dark-800 dark:bg-dark-900">
            <div class="grid gap-px bg-gray-200 dark:bg-dark-800 lg:grid-cols-4">
              <div
                v-for="metric in pricingMetrics"
                :key="metric.key"
                class="bg-white p-6 dark:bg-dark-900"
              >
                <p class="text-sm font-bold text-gray-500 dark:text-dark-400">{{ t(metric.labelKey) }}</p>
                <p class="mt-3 bg-gradient-to-r from-primary-600 to-emerald-500 bg-clip-text text-3xl font-black text-transparent">
                  {{ metric.value }}
                </p>
                <p class="mt-3 text-sm leading-6 text-gray-600 dark:text-dark-300">{{ t(metric.descKey) }}</p>
              </div>
            </div>
          </div>

          <div class="mt-12 text-center">
            <RouterLink
              to="/register"
              class="inline-flex items-center rounded-2xl bg-primary-600 px-8 py-4 text-base font-extrabold text-white shadow-xl shadow-primary-500/20 transition hover:bg-primary-700"
            >
              {{ t('home.hero.primaryAction') }}
              <Icon name="arrowRight" size="sm" class="ml-2" :stroke-width="2" />
            </RouterLink>
          </div>
        </div>
      </section>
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

const advantageCards = [
  {
    key: 'openai',
    icon: 'cpu',
    badgeKey: 'home.advantage.cards.openai.badge',
    titleKey: 'home.advantage.cards.openai.title',
    descKey: 'home.advantage.cards.openai.desc',
    pointKeys: [
      'home.advantage.cards.openai.points.p1',
      'home.advantage.cards.openai.points.p2',
      'home.advantage.cards.openai.points.p3',
      'home.advantage.cards.openai.points.p4'
    ]
  },
  {
    key: 'claude',
    icon: 'terminal',
    badgeKey: 'home.advantage.cards.claude.badge',
    titleKey: 'home.advantage.cards.claude.title',
    descKey: 'home.advantage.cards.claude.desc',
    pointKeys: [
      'home.advantage.cards.claude.points.p1',
      'home.advantage.cards.claude.points.p2',
      'home.advantage.cards.claude.points.p3',
      'home.advantage.cards.claude.points.p4'
    ]
  },
  {
    key: 'gemini',
    icon: 'sparkles',
    badgeKey: 'home.advantage.cards.gemini.badge',
    titleKey: 'home.advantage.cards.gemini.title',
    descKey: 'home.advantage.cards.gemini.desc',
    pointKeys: [
      'home.advantage.cards.gemini.points.p1',
      'home.advantage.cards.gemini.points.p2',
      'home.advantage.cards.gemini.points.p3',
      'home.advantage.cards.gemini.points.p4'
    ]
  }
] as const

const pricingMetrics = [
  { key: 'billing', value: 'Token', labelKey: 'marketing.pricing.metrics.billing.title', descKey: 'marketing.pricing.metrics.billing.desc' },
  { key: 'saving', value: '95%+', labelKey: 'marketing.pricing.metrics.saving.title', descKey: 'marketing.pricing.metrics.saving.desc' },
  { key: 'model', value: '100+', labelKey: 'marketing.pricing.metrics.model.title', descKey: 'marketing.pricing.metrics.model.desc' },
  { key: 'rate', value: '1:1', labelKey: 'marketing.pricing.metrics.rate.title', descKey: 'marketing.pricing.metrics.rate.desc' }
] as const
</script>
