/**
 * Vitest 测试环境设置
 * 提供全局 mock 和测试工具
 */
import { config } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { defineComponent } from 'vue'
import { vi } from 'vitest'
import i18n from '@/i18n'

const TestLayout = defineComponent({
  name: 'TestLayout',
  template: '<main><slot /></main>'
})

vi.mock('@/components/layout/AppLayout.vue', () => ({ default: TestLayout }))
vi.mock('@/components/layout/AuthLayout.vue', () => ({ default: TestLayout }))
vi.mock('@/components/common/LocaleSwitcher.vue', () => ({
  default: defineComponent({ name: 'LocaleSwitcher', template: '<span />' })
}))
vi.mock('@/components/common/ImageUpload.vue', () => ({
  default: defineComponent({
    name: 'ImageUpload',
    props: {
      modelValue: { type: String, default: '' },
      uploadLabel: { type: String, default: '' },
      removeLabel: { type: String, default: '' },
      placeholder: { type: String, default: '' }
    },
    template:
      '<div class="image-upload-stub" :data-model-value="modelValue" :data-upload-label="uploadLabel" :data-remove-label="removeLabel" :data-placeholder="placeholder" />'
  })
}))
vi.mock('@/components/payment/PaymentProviderList.vue', () => ({
  default: defineComponent({
    name: 'PaymentProviderList',
    props: { providers: { type: Array, default: () => [] } },
    emits: ['toggleField'],
    template:
      '<button v-for="provider in providers" :key="provider.id" class="provider-toggle-stub" type="button" @click="$emit(\'toggleField\', provider, \'enabled\')">toggle provider</button>'
  })
}))

function createMemoryStorage(): Storage {
  const values = new Map<string, string>()

  return {
    get length() {
      return values.size
    },
    clear() {
      values.clear()
    },
    getItem(key: string) {
      return values.has(key) ? values.get(key)! : null
    },
    key(index: number) {
      return Array.from(values.keys())[index] ?? null
    },
    removeItem(key: string) {
      values.delete(key)
    },
    setItem(key: string, value: string) {
      values.set(key, String(value))
    }
  }
}

if (typeof globalThis.localStorage === 'undefined' || typeof globalThis.localStorage.getItem !== 'function') {
  Object.defineProperty(globalThis, 'localStorage', {
    configurable: true,
    value: createMemoryStorage()
  })
}

if (typeof window !== 'undefined' && typeof window.localStorage.getItem !== 'function') {
  Object.defineProperty(window, 'localStorage', {
    configurable: true,
    value: globalThis.localStorage
  })
}

const matchMediaMock = vi.fn((query: string) => ({
  matches: false,
  media: query,
  onchange: null,
  addListener: vi.fn(),
  removeListener: vi.fn(),
  addEventListener: vi.fn(),
  removeEventListener: vi.fn(),
  dispatchEvent: vi.fn(),
})) as unknown as typeof window.matchMedia

if (typeof window !== 'undefined' && typeof window.matchMedia === 'undefined') {
  Object.defineProperty(window, 'matchMedia', {
    configurable: true,
    value: matchMediaMock
  })
}

// Mock requestIdleCallback (Safari < 15 不支持)
if (typeof globalThis.requestIdleCallback === 'undefined') {
  globalThis.requestIdleCallback = ((callback: IdleRequestCallback) => {
    return window.setTimeout(() => callback({ didTimeout: false, timeRemaining: () => 50 }), 1)
  }) as unknown as typeof requestIdleCallback
}

if (typeof globalThis.cancelIdleCallback === 'undefined') {
  globalThis.cancelIdleCallback = ((id: number) => {
    window.clearTimeout(id)
  }) as unknown as typeof cancelIdleCallback
}

// Mock matchMedia (jsdom 未实现;DataTable 等组件依赖它做桌面/移动分支)
if (typeof window !== 'undefined' && typeof window.matchMedia !== 'function') {
  window.matchMedia = ((query: string) => ({
    matches: true, // 测试默认按桌面视口渲染表格
    media: query,
    onchange: null,
    addListener: vi.fn(),
    removeListener: vi.fn(),
    addEventListener: vi.fn(),
    removeEventListener: vi.fn(),
    dispatchEvent: vi.fn(),
  })) as unknown as typeof window.matchMedia
}

// Mock IntersectionObserver
class MockIntersectionObserver {
  observe = vi.fn()
  disconnect = vi.fn()
  unobserve = vi.fn()
}

globalThis.IntersectionObserver = MockIntersectionObserver as unknown as typeof IntersectionObserver

// Mock ResizeObserver
class MockResizeObserver {
  observe = vi.fn()
  disconnect = vi.fn()
  unobserve = vi.fn()
}

globalThis.ResizeObserver = MockResizeObserver as unknown as typeof ResizeObserver

if (typeof HTMLCanvasElement !== 'undefined') {
  HTMLCanvasElement.prototype.getContext = vi.fn(() => ({
    clearRect: vi.fn(),
    createImageData: vi.fn(() => ({ data: [] })),
    fillRect: vi.fn(),
    getImageData: vi.fn(() => ({ data: [] })),
    putImageData: vi.fn(),
  })) as unknown as HTMLCanvasElement['getContext']
}

// Vue Test Utils 全局配置
const pinia = createPinia()
setActivePinia(pinia)

config.global.stubs = {
  AppLayout: {
    template: '<main><slot /></main>'
  },
  AuthLayout: {
    template: '<main><slot /></main>'
  },
  LocaleSwitcher: true
}

config.global.plugins = [pinia, i18n]

// 设置全局测试超时
vi.setConfig({ testTimeout: 10000 })
