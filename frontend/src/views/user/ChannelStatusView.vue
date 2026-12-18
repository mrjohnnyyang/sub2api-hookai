<template>
  <ChannelStatusV3View v-if="mode === 'v3'" />
  <ChannelStatusV1View v-else-if="mode === 'v1'" />
  <ChannelStatusV2View v-else />
</template>

<script setup lang="ts">
import { computed, defineAsyncComponent } from 'vue'
import { isChannelMonitorV1Mode, isChannelMonitorV3Mode } from '@/utils/featureFlags'

const ChannelStatusV1View = defineAsyncComponent(() => import('./ChannelStatusV1View.vue'))
const ChannelStatusV2View = defineAsyncComponent(() => import('./ChannelStatusV2View.vue'))
const ChannelStatusV3View = defineAsyncComponent(() => import('./ChannelStatusV3View.vue'))

const mode = computed(() => (isChannelMonitorV3Mode() ? 'v3' : isChannelMonitorV1Mode() ? 'v1' : 'v2'))
</script>
