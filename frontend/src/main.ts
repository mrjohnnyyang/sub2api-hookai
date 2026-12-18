import { createApp } from 'vue'
import { createPinia } from 'pinia'
import App from './App.vue'
import router from './router'
import i18n, { initI18n } from './i18n'
import { resolveRouteLocaleScopes } from './i18n/scopes'
import { useAppStore } from '@/stores/app'
import { applySiteTheme } from '@/composables/useSiteTheme'
import { updateFavicon } from '@/utils/branding'
import { isIOSDevice } from '@/utils/device'
import './style.css'

function initIOSViewportZoomFix() {
  // iOS Safari 在输入框字号小于 16px 时聚焦会自动放大页面，且失焦后不会恢复。
  // 限制 maximum-scale 可阻止该行为；iOS 10+ 用户仍可双指手动缩放，不影响可访问性。
  // 仅在 iOS 设备上注入，避免影响 Android Chrome 的手动缩放能力。
  if (!isIOSDevice()) return

  const viewport = document.querySelector('meta[name="viewport"]')
  if (!viewport) return

  const content = viewport.getAttribute('content') || ''
  if (/maximum-scale/i.test(content)) return
  viewport.setAttribute('content', `${content}, maximum-scale=1.0`)
}

async function bootstrap() {
  initIOSViewportZoomFix()

  const app = createApp(App)
  const pinia = createPinia()
  app.use(pinia)

  // Initialize settings from injected config BEFORE mounting (prevents flash)
  // This must happen after pinia is installed but before router and i18n
  const appStore = useAppStore()
  appStore.initFromInjectedConfig()
  // Site theme (colors, radius, font) and the light/dark class, before the first paint.
  // The visitor's saved choice (localStorage "theme") wins over the site default mode.
  applySiteTheme(appStore.cachedPublicSettings, { colorMode: true })

  // Set document title immediately after config is loaded
  if (appStore.siteName && appStore.siteName !== 'Sub2API') {
    document.title = `${appStore.siteName} - AI API Gateway`
  }
  updateFavicon(appStore.siteLogo)

  // Predict the initial route's locale scopes from saved auth state (pure sync read)
  // so core + console/admin translations and the lazy route chunk download in parallel
  // instead of a 3-hop serial waterfall (core -> route chunk -> console/admin).
  let initialAuthenticated = false
  let initialPrivileged = false
  try {
    const savedToken = localStorage.getItem('auth_token')
    const savedUser = localStorage.getItem('auth_user')
    if (savedToken && savedUser) {
      const parsed = JSON.parse(savedUser) as { role?: string }
      initialAuthenticated = true
      initialPrivileged = parsed?.role === 'admin' || parsed?.role === 'observer'
    }
  } catch {
    // Fallback safely to core/route-resolved scopes
  }
  const initialScopes = resolveRouteLocaleScopes(
    window.location.pathname || '/',
    initialAuthenticated,
    initialPrivileged
  )

  const i18nReady = initI18n(initialScopes)

  app.use(router)
  app.use(i18n)

  // Parallel wait: initial translations + route component resolution complete together
  await Promise.all([i18nReady, router.isReady()])
  app.mount('#app')
}

bootstrap()
