<template>
  <div class="min-h-screen bg-white text-gray-950 dark:bg-dark-950 dark:text-white">
    <header class="sticky top-0 z-50 border-b border-gray-200/80 bg-white/90 backdrop-blur-md dark:border-dark-800/80 dark:bg-dark-950/90">
      <nav class="mx-auto flex min-h-16 max-w-[1440px] items-center gap-4 px-4 sm:px-6 lg:px-8">
        <RouterLink to="/home" class="flex min-w-0 shrink-0 items-center gap-3">
          <span class="flex h-9 w-9 items-center justify-center overflow-hidden rounded-lg bg-white shadow-sm ring-1 ring-gray-200 dark:bg-dark-900 dark:ring-dark-700">
            <img :src="siteLogo || '/logo.png'" alt="Logo" class="h-full w-full object-contain" />
          </span>
          <span class="truncate text-lg font-extrabold text-gray-950 dark:text-white">{{ siteName }}</span>
        </RouterLink>

        <div class="hidden min-w-0 flex-1 items-center justify-center gap-1 md:flex">
          <RouterLink
            v-for="item in topNav"
            :key="item.to"
            :to="item.to"
            class="rounded-lg px-3 py-2 text-sm font-bold transition-colors"
            :class="isTopNavActive(item.to)
              ? 'bg-primary-50 text-primary-700 dark:bg-primary-950/40 dark:text-primary-300'
              : 'text-gray-600 hover:bg-gray-100 hover:text-gray-950 dark:text-dark-300 dark:hover:bg-dark-800 dark:hover:text-white'"
          >
            {{ item.label }}
          </RouterLink>
        </div>

        <div class="ml-auto flex shrink-0 items-center gap-2">
          <LocaleSwitcher />
          <RouterLink
            to="/dashboard"
            class="rounded-lg bg-primary-600 px-4 py-2 text-sm font-bold text-white shadow-lg shadow-primary-500/20 transition hover:bg-primary-700"
          >
            控制台
          </RouterLink>
        </div>
      </nav>

      <div class="border-t border-gray-100 px-2 py-2 dark:border-dark-800 md:hidden">
        <div class="flex gap-2 overflow-x-auto">
          <RouterLink
            v-for="item in topNav"
            :key="item.to"
            :to="item.to"
            class="shrink-0 rounded-lg px-3 py-2 text-sm font-bold"
            :class="isTopNavActive(item.to)
              ? 'bg-primary-50 text-primary-700 dark:bg-primary-950/40 dark:text-primary-300'
              : 'text-gray-600 dark:text-dark-300'"
          >
            {{ item.label }}
          </RouterLink>
        </div>
      </div>
    </header>

    <main class="mx-auto grid max-w-[1440px] grid-cols-1 lg:grid-cols-[280px_minmax(0,1fr)_240px]">
      <aside class="hidden border-r border-gray-200 px-4 py-8 dark:border-dark-800 lg:block">
        <nav class="sticky top-24 max-h-[calc(100vh-7rem)] overflow-y-auto pr-2">
          <div v-for="section in sidebarSections" :key="section.title" class="mb-7">
            <h2 class="mb-2 px-3 text-xs font-extrabold uppercase tracking-[0.14em] text-gray-400 dark:text-dark-400">
              {{ section.title }}
            </h2>
            <div class="space-y-1">
              <RouterLink
                v-for="item in section.items"
                :key="item.to"
                :to="item.to"
                class="block rounded-lg px-3 py-2 text-sm font-semibold transition-colors"
                :class="route.path === item.to
                  ? 'bg-primary-50 text-primary-700 dark:bg-primary-950/40 dark:text-primary-300'
                  : 'text-gray-600 hover:bg-gray-100 hover:text-gray-950 dark:text-dark-300 dark:hover:bg-dark-800 dark:hover:text-white'"
              >
                {{ item.label }}
              </RouterLink>
            </div>
          </div>
        </nav>
      </aside>

      <article class="min-w-0 px-5 py-8 sm:px-8 lg:px-12">
        <div class="mx-auto max-w-4xl">
          <p class="text-sm font-extrabold text-primary-600 dark:text-primary-300">{{ currentPage.group }}</p>
          <h1 class="mt-3 text-4xl font-black tracking-normal text-gray-950 dark:text-white md:text-5xl">
            {{ currentPage.title }}
          </h1>
          <p class="mt-5 text-lg font-semibold leading-8 text-gray-600 dark:text-dark-300">
            {{ currentPage.description }}
          </p>

          <div class="mt-8 flex flex-wrap gap-3">
            <RouterLink
              to="/keys"
              class="inline-flex items-center rounded-lg bg-primary-600 px-4 py-2.5 text-sm font-extrabold text-white shadow-lg shadow-primary-500/20 transition hover:bg-primary-700"
            >
              <Icon name="key" size="sm" class="mr-2" />
              创建 API Key
            </RouterLink>
            <RouterLink
              to="/model-hub"
              class="inline-flex items-center rounded-lg border border-gray-200 bg-white px-4 py-2.5 text-sm font-extrabold text-gray-800 transition hover:border-primary-200 hover:text-primary-700 dark:border-dark-800 dark:bg-dark-900 dark:text-dark-100 dark:hover:text-primary-300"
            >
              <Icon name="grid" size="sm" class="mr-2" />
              模型广场
            </RouterLink>
          </div>

          <section v-for="section in currentPage.sections" :id="section.id" :key="section.id" class="doc-block">
            <h2>{{ section.title }}</h2>
            <p v-for="paragraph in section.paragraphs" :key="paragraph">{{ paragraph }}</p>

            <div v-if="section.cards" class="mt-5 grid gap-4 md:grid-cols-2">
              <div v-for="card in section.cards" :key="card.title" class="doc-card">
                <Icon :name="card.icon" size="md" class="text-primary-600 dark:text-primary-300" />
                <h3>{{ card.title }}</h3>
                <p>{{ card.desc }}</p>
              </div>
            </div>

            <ol v-if="section.steps" class="doc-steps">
              <li v-for="step in section.steps" :key="step.title">
                <span>{{ step.number }}</span>
                <div>
                  <h3>{{ step.title }}</h3>
                  <p>{{ step.desc }}</p>
                </div>
              </li>
            </ol>

            <div v-if="section.table" class="mt-5 overflow-x-auto rounded-lg border border-gray-200 dark:border-dark-800">
              <table class="doc-table">
                <thead>
                  <tr>
                    <th v-for="head in section.table.headers" :key="head">{{ head }}</th>
                  </tr>
                </thead>
                <tbody>
                  <tr v-for="row in section.table.rows" :key="row.join('-')">
                    <td v-for="cell in row" :key="cell">{{ cell }}</td>
                  </tr>
                </tbody>
              </table>
            </div>

            <CodeBlock v-if="section.code" :code="section.code" />

            <div v-if="section.callout" class="doc-callout">
              <Icon name="infoCircle" size="sm" class="mt-0.5 shrink-0 text-primary-600 dark:text-primary-300" />
              <p>{{ section.callout }}</p>
            </div>
          </section>

          <nav class="mt-12 flex flex-col gap-3 border-t border-gray-200 pt-6 dark:border-dark-800 sm:flex-row sm:items-center sm:justify-between">
            <RouterLink
              v-if="previousPage"
              :to="previousPage.path"
              class="inline-flex items-center text-sm font-extrabold text-gray-600 hover:text-primary-700 dark:text-dark-300 dark:hover:text-primary-300"
            >
              <Icon name="arrowLeft" size="sm" class="mr-2" />
              {{ previousPage.title }}
            </RouterLink>
            <span v-else></span>
            <RouterLink
              v-if="nextPage"
              :to="nextPage.path"
              class="inline-flex items-center justify-end text-sm font-extrabold text-gray-600 hover:text-primary-700 dark:text-dark-300 dark:hover:text-primary-300"
            >
              {{ nextPage.title }}
              <Icon name="arrowRight" size="sm" class="ml-2" />
            </RouterLink>
          </nav>
        </div>
      </article>

      <aside class="hidden border-l border-gray-200 px-4 py-8 dark:border-dark-800 lg:block">
        <nav class="sticky top-24">
          <h2 class="px-3 text-xs font-extrabold uppercase tracking-[0.14em] text-gray-400 dark:text-dark-400">
            页面导航
          </h2>
          <div class="mt-3 space-y-1">
            <a
              v-for="section in currentPage.sections"
              :key="section.id"
              :href="`#${section.id}`"
              class="block border-l-2 border-transparent px-3 py-1.5 text-sm font-semibold text-gray-500 transition hover:border-primary-500 hover:text-primary-700 dark:text-dark-400 dark:hover:text-primary-300"
            >
              {{ section.title }}
            </a>
          </div>
        </nav>
      </aside>
    </main>
  </div>
</template>

<script setup lang="ts">
import { computed, defineComponent, h } from 'vue'
import { useRoute } from 'vue-router'
import { useAppStore } from '@/stores'
import LocaleSwitcher from '@/components/common/LocaleSwitcher.vue'
import Icon from '@/components/icons/Icon.vue'

type IconName = InstanceType<typeof Icon>['$props']['name']

interface DocCard {
  title: string
  desc: string
  icon: IconName
}

interface DocStep {
  number: string
  title: string
  desc: string
}

interface DocTable {
  headers: string[]
  rows: string[][]
}

interface DocSection {
  id: string
  title: string
  paragraphs: string[]
  cards?: DocCard[]
  steps?: DocStep[]
  table?: DocTable
  code?: string
  callout?: string
}

interface DocPage {
  path: string
  group: string
  title: string
  description: string
  sections: DocSection[]
}

const route = useRoute()
const appStore = useAppStore()

const siteName = computed(() => appStore.cachedPublicSettings?.site_name || appStore.siteName || '芋圆 AI')
const siteLogo = computed(() => appStore.cachedPublicSettings?.site_logo || appStore.siteLogo || '')

const topNav = [
  { label: '指南', to: '/guide/introduction.html' },
  { label: 'API 参考', to: '/reference/endpoints.html' },
  { label: '计费', to: '/billing/overview.html' },
  { label: 'FAQ', to: '/faq.html' },
] as const

const sidebarSections = [
  {
    title: '站点介绍',
    items: [
      { label: '简介', to: '/guide/introduction.html' },
      { label: '快速开始', to: '/guide/getting-started.html' },
    ],
  },
  {
    title: '快速接入',
    items: [
      { label: 'Claude Code', to: '/guide/claude-code.html' },
      { label: 'Claude Desktop', to: '/guide/claude-desktop.html' },
      { label: 'Cursor', to: '/guide/cursor.html' },
      { label: 'Codex CLI', to: '/guide/codex.html' },
      { label: 'Codex Desktop', to: '/guide/codex-desktop.html' },
      { label: 'Windsurf', to: '/guide/windsurf.html' },
      { label: '其他客户端', to: '/guide/other-clients.html' },
    ],
  },
  {
    title: 'SDK 集成',
    items: [
      { label: 'OpenAI SDK', to: '/guide/openai-sdk.html' },
      { label: 'Anthropic SDK', to: '/guide/anthropic-sdk.html' },
    ],
  },
  {
    title: '进阶指南',
    items: [
      { label: '进阶使用技巧', to: '/guide/advanced-tips.html' },
      { label: '推荐全局规则', to: '/guide/recommended-rules.html' },
    ],
  },
  {
    title: 'API 参考',
    items: [
      { label: 'API 端点', to: '/reference/endpoints.html' },
      { label: '模型列表', to: '/reference/models.html' },
      { label: '错误码', to: '/reference/errors.html' },
    ],
  },
  {
    title: '计费',
    items: [
      { label: '计费说明', to: '/billing/overview.html' },
      { label: 'FAQ', to: '/faq.html' },
    ],
  },
] as const

const docsBaseUrl = 'https://sub.hookai.shop'
const openaiBaseUrl = `${docsBaseUrl}/v1`

const defaultSections = {
  quickStart: {
    id: 'quick-start',
    title: '快速开始',
    paragraphs: ['使用芋圆 AI 接入模型只需要三步：创建 API Key、选择协议端点、在客户端中填写 Base URL 与 Key。'],
    steps: [
      { number: '01', title: '登录控制台', desc: '进入控制台后打开 API 密钥页面。' },
      { number: '02', title: '创建 API Key', desc: '点击创建密钥，选择可用分组，并保存生成的密钥。' },
      { number: '03', title: '配置客户端', desc: '按 OpenAI、Anthropic 或 Gemini 协议填写 Base URL 和 API Key。' },
      { number: '04', title: '验证调用', desc: '先发送轻量请求确认连通，再切换到生产工作流。' },
    ],
  },
  clientMatrix: {
    id: 'supported-clients',
    title: '支持的客户端',
    paragraphs: ['主流 Coding Agent 和 SDK 都可以通过协议兼容方式接入。'],
    table: {
      headers: ['客户端', '协议', 'Base URL', '建议用途'],
      rows: [
        ['Claude Code', 'Anthropic', docsBaseUrl, 'Claude Code、Messages API'],
        ['Claude Desktop', 'Anthropic', docsBaseUrl, '桌面端模型调用'],
        ['Codex CLI', 'OpenAI', openaiBaseUrl, '命令行 Coding Agent'],
        ['Codex Desktop', 'OpenAI', openaiBaseUrl, '桌面 Coding Agent'],
        ['Cursor', 'OpenAI', openaiBaseUrl, '编辑器模型配置'],
        ['Windsurf', 'OpenAI', openaiBaseUrl, '编辑器模型配置'],
      ],
    },
  },
} satisfies Record<string, DocSection>

const pages: DocPage[] = [
  {
    path: '/guide/introduction.html',
    group: '指南',
    title: '简介',
    description: '芋圆 AI 是面向开发者和 Coding Agent 的多协议 API 中转服务。',
    sections: [
      {
        id: 'what-is',
        title: '什么是芋圆 AI',
        paragraphs: [
          '芋圆 AI 将 OpenAI、Anthropic、Gemini 等模型协议聚合到统一网关。你可以用一个账户管理 API Key、分组、余额和用量，并在不同客户端中快速切换模型。',
          '平台适合 Claude Code、Codex、Cursor、Windsurf 等 Coding Agent，也适合服务端 SDK 与自动化工作流。'
        ],
      },
      {
        id: 'core-features',
        title: '核心功能',
        paragraphs: ['围绕开发者接入和生产调用，平台提供密钥管理、协议兼容、模型广场、透明计费和状态监控。'],
        cards: [
          { title: '协议兼容', desc: '支持 OpenAI、Anthropic、Gemini 常用接口格式。', icon: 'sync' },
          { title: 'API Key 管理', desc: '登录后创建、启停和删除密钥，按分组控制可用模型。', icon: 'key' },
          { title: '模型广场', desc: '查看后台可售模型、基础价格、分组渠道和上下文信息。', icon: 'grid' },
          { title: '状态监控', desc: '读取真实渠道监控结果，辅助判断生产调用健康度。', icon: 'server' },
        ],
      },
      defaultSections.clientMatrix,
      defaultSections.quickStart,
    ],
  },
  {
    path: '/guide/getting-started.html',
    group: '指南',
    title: '快速开始',
    description: '从创建密钥到完成第一次调用，按步骤完成芋圆 AI 接入。',
    sections: [
      defaultSections.quickStart,
      {
        id: 'first-request',
        title: '发送第一次请求',
        paragraphs: ['创建 API Key 后，可以使用 OpenAI 兼容接口先验证模型是否可用。'],
        code: `curl ${openaiBaseUrl}/chat/completions \\
  -H "Authorization: Bearer sk-your-api-key" \\
  -H "Content-Type: application/json" \\
  -d '{
    "model": "gpt-5.5",
    "messages": [{"role": "user", "content": "Hello from 芋圆 AI"}]
  }'`,
      },
      {
        id: 'next',
        title: '下一步',
        paragraphs: ['如果你使用 Claude Code，请进入 Claude Code 指南；如果使用 Codex、Cursor 或 Windsurf，请选择 OpenAI 兼容协议的接入指南。'],
        callout: '模型名称、分组价格和可用状态以控制台与模型广场展示为准。',
      },
    ],
  },
  {
    path: '/guide/claude-code.html',
    group: '快速接入',
    title: 'Claude Code',
    description: '使用 Anthropic 协议让 Claude Code 通过芋圆 AI 调用模型。',
    sections: [
      {
        id: 'env',
        title: '环境变量配置',
        paragraphs: ['Claude Code 使用 Anthropic Messages API。创建密钥后，在终端配置以下变量。'],
        code: `export ANTHROPIC_AUTH_TOKEN="sk-your-api-key"
export ANTHROPIC_BASE_URL="${docsBaseUrl}"

claude`,
      },
      {
        id: 'tips',
        title: '使用建议',
        paragraphs: ['建议先用简单任务验证连接，再打开长期开发会话。状态波动时可切换备用分组或稍后重试。'],
      },
    ],
  },
  {
    path: '/guide/claude-desktop.html',
    group: '快速接入',
    title: 'Claude Desktop',
    description: '在桌面客户端中配置 Anthropic 协议的 Base URL 和 API Key。',
    sections: [
      {
        id: 'config',
        title: '配置方式',
        paragraphs: ['在客户端支持自定义 Anthropic Base URL 时，将端点填写为芋圆 AI 地址，并使用控制台创建的 API Key。'],
        table: {
          headers: ['字段', '值'],
          rows: [
            ['API Key', 'sk-your-api-key'],
            ['Base URL', docsBaseUrl],
            ['协议', 'Anthropic Messages API'],
          ],
        },
      },
      {
        id: 'check',
        title: '验证',
        paragraphs: ['保存配置后发送一条短消息，确认响应正常后再开始正式工作。'],
      },
    ],
  },
  {
    path: '/guide/cursor.html',
    group: '快速接入',
    title: 'Cursor',
    description: '通过 OpenAI 兼容协议在 Cursor 中接入芋圆 AI。',
    sections: [
      {
        id: 'settings',
        title: '模型设置',
        paragraphs: ['在 Cursor 的模型设置中启用自定义 OpenAI 兼容端点。'],
        table: {
          headers: ['字段', '值'],
          rows: [
            ['API Key', 'sk-your-api-key'],
            ['Base URL', openaiBaseUrl],
            ['Model', 'gpt-5.5 或模型广场中的可用模型'],
          ],
        },
      },
      {
        id: 'notes',
        title: '注意事项',
        paragraphs: ['如果客户端校验模型列表，请先确认 API Key 所属分组包含目标模型。'],
      },
    ],
  },
  {
    path: '/guide/codex.html',
    group: '快速接入',
    title: 'Codex CLI',
    description: '使用 OpenAI 兼容协议在 Codex CLI 中接入芋圆 AI。',
    sections: [
      {
        id: 'env',
        title: '环境变量',
        paragraphs: ['Codex CLI 通常读取 OpenAI API Key 与 Base URL。'],
        code: `export OPENAI_API_KEY="sk-your-api-key"
export OPENAI_BASE_URL="${openaiBaseUrl}"

codex`,
      },
      {
        id: 'model',
        title: '模型选择',
        paragraphs: ['优先选择模型广场中可用的主流模型，例如 gpt-5.5、gpt-5.4、gpt-4.1-mini 或 gpt-4o-mini。'],
      },
    ],
  },
  {
    path: '/guide/codex-desktop.html',
    group: '快速接入',
    title: 'Codex Desktop',
    description: '在桌面端 Coding Agent 中使用 OpenAI 兼容协议。',
    sections: [
      {
        id: 'config',
        title: '配置字段',
        paragraphs: ['在桌面端设置页填写 OpenAI 兼容 Base URL、API Key 和模型名称。'],
        table: {
          headers: ['字段', '值'],
          rows: [
            ['Base URL', openaiBaseUrl],
            ['API Key', 'sk-your-api-key'],
            ['推荐模型', 'gpt-5.5 / gpt-5.4'],
          ],
        },
      },
    ],
  },
  {
    path: '/guide/windsurf.html',
    group: '快速接入',
    title: 'Windsurf',
    description: '通过 OpenAI 兼容设置把 Windsurf 连接到芋圆 AI。',
    sections: [
      {
        id: 'settings',
        title: '接入配置',
        paragraphs: ['在 Windsurf 的模型供应商设置中选择 OpenAI Compatible，填入以下信息。'],
        table: {
          headers: ['字段', '值'],
          rows: [
            ['Provider', 'OpenAI Compatible'],
            ['Base URL', openaiBaseUrl],
            ['API Key', 'sk-your-api-key'],
          ],
        },
      },
    ],
  },
  {
    path: '/guide/other-clients.html',
    group: '快速接入',
    title: '其他客户端',
    description: '只要客户端支持自定义 Base URL，就可以按协议接入芋圆 AI。',
    sections: [
      defaultSections.clientMatrix,
      {
        id: 'rule',
        title: '判断协议',
        paragraphs: ['如果客户端要求 OpenAI API Key 和 OpenAI Base URL，使用 /v1 端点；如果要求 Anthropic API Key 或 Claude Base URL，使用根域名端点；Gemini 客户端通常使用 /v1beta。'],
      },
    ],
  },
  {
    path: '/guide/openai-sdk.html',
    group: 'SDK 集成',
    title: 'OpenAI SDK',
    description: '使用 OpenAI 官方兼容 SDK 调用芋圆 AI 的 OpenAI 协议端点。',
    sections: [
      {
        id: 'typescript',
        title: 'TypeScript 示例',
        paragraphs: ['把 SDK 的 baseURL 指向芋圆 AI 即可。'],
        code: `import OpenAI from "openai"

const client = new OpenAI({
  apiKey: process.env.OPENAI_API_KEY,
  baseURL: "${openaiBaseUrl}"
})

const completion = await client.chat.completions.create({
  model: "gpt-5.5",
  messages: [{ role: "user", content: "Hello" }]
})`,
      },
      {
        id: 'endpoints',
        title: '可用端点',
        paragraphs: ['常用端点包括 /v1/chat/completions、/v1/responses、/v1/models。'],
      },
    ],
  },
  {
    path: '/guide/anthropic-sdk.html',
    group: 'SDK 集成',
    title: 'Anthropic SDK',
    description: '使用 Anthropic SDK 调用芋圆 AI 的 Anthropic 协议端点。',
    sections: [
      {
        id: 'typescript',
        title: 'TypeScript 示例',
        paragraphs: ['将 SDK 的 baseURL 指向芋圆 AI 根域名。'],
        code: `import Anthropic from "@anthropic-ai/sdk"

const client = new Anthropic({
  apiKey: process.env.ANTHROPIC_AUTH_TOKEN,
  baseURL: "${docsBaseUrl}"
})

const message = await client.messages.create({
  model: "claude-sonnet-4-5",
  max_tokens: 1024,
  messages: [{ role: "user", content: "Hello" }]
})`,
      },
    ],
  },
  {
    path: '/guide/advanced-tips.html',
    group: '进阶指南',
    title: '进阶使用技巧',
    description: '让生产调用更稳定、更容易排障。',
    sections: [
      {
        id: 'retries',
        title: '重试与超时',
        paragraphs: ['客户端应设置合理超时，并对临时 5xx、网络波动或上游限流做指数退避重试。不要对非幂等业务动作无限重试。'],
      },
      {
        id: 'fallback',
        title: '模型与分组回退',
        paragraphs: ['为关键任务准备备用模型或备用分组。状态监控页面出现异常时，可以临时切换到健康渠道。'],
      },
      {
        id: 'usage',
        title: '用量排查',
        paragraphs: ['通过控制台用量页面查看请求记录、模型、token 和扣费情况。'],
      },
    ],
  },
  {
    path: '/guide/recommended-rules.html',
    group: '进阶指南',
    title: '推荐全局规则',
    description: '给 Coding Agent 配置统一的调用和安全边界。',
    sections: [
      {
        id: 'agent-rules',
        title: '建议规则',
        paragraphs: ['建议要求 Agent 不打印 API Key，不把密钥写入仓库，不在日志中输出完整请求头，并在模型不可用时先重试或切换备用模型。'],
        callout: 'API Key 只应通过环境变量、密钥管理或客户端安全配置注入。',
      },
    ],
  },
  {
    path: '/reference/endpoints.html',
    group: 'API 参考',
    title: 'API 端点',
    description: '芋圆 AI 支持主流协议的常用端点，所有调用都使用 API Key 鉴权。',
    sections: [
      {
        id: 'auth',
        title: '鉴权',
        paragraphs: ['请求头使用 Bearer Token。'],
        code: `Authorization: Bearer sk-your-api-key`,
      },
      {
        id: 'openai',
        title: 'OpenAI 兼容端点',
        paragraphs: ['适用于 Codex、Cursor、Windsurf、OpenAI SDK 和其他 OpenAI Compatible 客户端。'],
        table: {
          headers: ['方法', '路径', '说明'],
          rows: [
            ['POST', '/v1/chat/completions', 'Chat Completions 兼容接口'],
            ['POST', '/v1/responses', 'Responses 兼容接口'],
            ['GET', '/v1/models', '模型列表'],
          ],
        },
      },
      {
        id: 'anthropic',
        title: 'Anthropic 兼容端点',
        paragraphs: ['适用于 Claude Code、Claude Desktop 和 Anthropic SDK。'],
        table: {
          headers: ['方法', '路径', '说明'],
          rows: [
            ['POST', '/v1/messages', 'Messages API'],
            ['POST', '/v1/messages/count_tokens', 'Token 统计'],
          ],
        },
      },
      {
        id: 'gemini',
        title: 'Gemini 兼容端点',
        paragraphs: ['适用于 Gemini 协议客户端。'],
        table: {
          headers: ['方法', '路径', '说明'],
          rows: [
            ['GET', '/v1beta/models', '模型列表'],
            ['POST', '/v1beta/models/{model}:generateContent', '内容生成'],
          ],
        },
      },
    ],
  },
  {
    path: '/reference/models.html',
    group: 'API 参考',
    title: '模型列表',
    description: '模型可用性、价格和分组渠道以模型广场为准。',
    sections: [
      {
        id: 'model-hub',
        title: '查看模型广场',
        paragraphs: ['模型广场读取后台当前售卖配置，展示主流模型、基础价格、分组价格、上下文和渠道信息。'],
        cards: [
          { title: '透明定价', desc: '按量计费，展示输入、输出、缓存读取和缓存创建价格。', icon: 'dollar' },
          { title: '分组渠道', desc: '按后台配置展示可售模型及分组倍率。', icon: 'grid' },
        ],
      },
      {
        id: 'recommended',
        title: '主流模型',
        paragraphs: ['公开模型广场优先展示 gpt-5.5、gpt-5.4、gpt-image-2、codex-auto-review、gpt-4.1-mini、gpt-4o-mini 等主流模型。'],
      },
    ],
  },
  {
    path: '/reference/errors.html',
    group: 'API 参考',
    title: '错误码',
    description: '根据状态码和错误信息定位鉴权、模型、额度或上游问题。',
    sections: [
      {
        id: 'codes',
        title: '常见错误',
        paragraphs: ['不同协议的错误体可能略有差异，但排查方向一致。'],
        table: {
          headers: ['状态码', '含义', '处理建议'],
          rows: [
            ['401', '鉴权失败', '检查 API Key 是否正确、是否带 Bearer 前缀'],
            ['403', '权限不足', '检查密钥分组、模型权限或账户状态'],
            ['404', '模型或端点不存在', '检查模型名称和协议路径'],
            ['429', '频率或额度限制', '降低并发，检查余额与限额'],
            ['5xx', '网关或上游异常', '稍后重试，查看状态监控'],
          ],
        },
      },
    ],
  },
  {
    path: '/billing/overview.html',
    group: '计费',
    title: '计费说明',
    description: '芋圆 AI 按实际调用量计费，模型价格和分组倍率透明展示。',
    sections: [
      {
        id: 'how-it-works',
        title: '计费口径',
        paragraphs: ['最终费用由模型基础价格、分组倍率、输入输出 token、缓存读写或图片等计费项共同决定。公开模型广场的人民币与美元按 1:1 展示，便于和余额口径对照。'],
        table: {
          headers: ['项目', '说明'],
          rows: [
            ['输入 token', '用户消息、系统提示词、工具输入等内容产生的 token'],
            ['输出 token', '模型生成内容产生的 token'],
            ['缓存读取', '支持缓存计费的模型会按缓存命中读取计费'],
            ['缓存创建', '支持缓存写入的模型会按缓存创建计费'],
            ['图片/按次', '图片或特殊模型可能按请求或输出图片计费'],
          ],
        },
      },
      {
        id: 'usage',
        title: '查询用量',
        paragraphs: ['登录后可在用量页面查看每个 API Key、模型和时间段的调用记录与费用。'],
      },
    ],
  },
  {
    path: '/faq.html',
    group: 'FAQ',
    title: '常见问题',
    description: '快速定位接入、模型、计费和状态监控问题。',
    sections: [
      {
        id: 'questions',
        title: '常见问题',
        paragraphs: [
          '需要改业务代码吗？多数 OpenAI 兼容客户端只需替换 Base URL 和 API Key。',
          '在哪里创建 API Key？登录后进入 API 密钥页面，点击创建密钥并选择分组。',
          '如何确认模型价格？打开模型广场查看当前后台可售模型和分组价格。',
          '如何判断服务是否可用？打开状态监控页面查看真实监控结果。',
        ],
      },
    ],
  },
]

const pageIndex = computed(() => {
  const path = route.path === '/docs' ? '/guide/introduction.html' : route.path
  const index = pages.findIndex(page => page.path === path)
  return index >= 0 ? index : 0
})

const currentPage = computed(() => pages[pageIndex.value])
const previousPage = computed(() => pages[pageIndex.value - 1] ?? null)
const nextPage = computed(() => pages[pageIndex.value + 1] ?? null)

function isTopNavActive(path: string): boolean {
  if (path.startsWith('/guide')) return route.path === '/docs' || route.path.startsWith('/guide/')
  if (path.startsWith('/reference')) return route.path.startsWith('/reference/')
  if (path.startsWith('/billing')) return route.path.startsWith('/billing/')
  return route.path === path
}

const CodeBlock = defineComponent({
  name: 'CodeBlock',
  props: {
    code: { type: String, required: true },
  },
  setup(props) {
    return () => h('div', { class: 'mt-5 overflow-hidden rounded-lg border border-dark-800 bg-dark-950' }, [
      h('div', { class: 'flex items-center gap-2 border-b border-white/10 px-4 py-3' }, [
        h('span', { class: 'h-2.5 w-2.5 rounded-full bg-red-500' }),
        h('span', { class: 'h-2.5 w-2.5 rounded-full bg-yellow-400' }),
        h('span', { class: 'h-2.5 w-2.5 rounded-full bg-green-500' }),
        h('span', { class: 'ml-2 text-xs font-semibold uppercase tracking-[0.16em] text-slate-500' }, 'example'),
      ]),
      h('pre', { class: 'overflow-x-auto p-5 text-sm leading-7 text-slate-200' }, [h('code', props.code)]),
    ])
  },
})
</script>

<style scoped>
.doc-block {
  scroll-margin-top: 96px;
  margin-top: 3rem;
  padding-top: 0.5rem;
}

.doc-block h2 {
  font-size: 1.75rem;
  line-height: 2.25rem;
  font-weight: 900;
  letter-spacing: 0;
  color: rgb(17 24 39);
}

.dark .doc-block h2 {
  color: white;
}

.doc-block > p {
  margin-top: 1rem;
  font-size: 1rem;
  line-height: 1.875rem;
  font-weight: 500;
  color: rgb(75 85 99);
}

.dark .doc-block > p {
  color: rgb(209 213 219);
}

.doc-card {
  border-radius: 0.5rem;
  border: 1px solid rgb(229 231 235);
  background: rgb(249 250 251);
  padding: 1.25rem;
}

.dark .doc-card {
  border-color: rgb(31 41 55);
  background: rgb(17 24 39 / 0.62);
}

.doc-card h3 {
  margin-top: 0.75rem;
  font-weight: 900;
  color: rgb(17 24 39);
}

.dark .doc-card h3 {
  color: white;
}

.doc-card p {
  margin-top: 0.5rem;
  font-size: 0.875rem;
  line-height: 1.5rem;
  color: rgb(75 85 99);
}

.dark .doc-card p {
  color: rgb(209 213 219);
}

.doc-steps {
  margin-top: 1.25rem;
  display: grid;
  gap: 0.75rem;
}

.doc-steps li {
  display: flex;
  gap: 1rem;
  border-radius: 0.5rem;
  border: 1px solid rgb(229 231 235);
  background: rgb(249 250 251);
  padding: 1rem;
}

.dark .doc-steps li {
  border-color: rgb(31 41 55);
  background: rgb(17 24 39 / 0.62);
}

.doc-steps span {
  display: flex;
  height: 2.25rem;
  width: 2.25rem;
  flex-shrink: 0;
  align-items: center;
  justify-content: center;
  border-radius: 0.5rem;
  background: rgb(79 70 229);
  font-size: 0.75rem;
  font-weight: 900;
  color: white;
}

.doc-steps h3 {
  font-weight: 900;
  color: rgb(17 24 39);
}

.dark .doc-steps h3 {
  color: white;
}

.doc-steps p {
  margin-top: 0.25rem;
  font-size: 0.875rem;
  line-height: 1.5rem;
  color: rgb(75 85 99);
}

.dark .doc-steps p {
  color: rgb(209 213 219);
}

.doc-table {
  width: 100%;
  min-width: 680px;
  border-collapse: collapse;
  font-size: 0.875rem;
}

.doc-table th {
  background: rgb(249 250 251);
  padding: 0.875rem 1rem;
  text-align: left;
  font-size: 0.75rem;
  font-weight: 900;
  text-transform: uppercase;
  letter-spacing: 0.08em;
  color: rgb(107 114 128);
}

.dark .doc-table th {
  background: rgb(31 41 55 / 0.65);
  color: rgb(156 163 175);
}

.doc-table td {
  border-top: 1px solid rgb(229 231 235);
  padding: 0.875rem 1rem;
  line-height: 1.5rem;
  color: rgb(75 85 99);
}

.dark .doc-table td {
  border-top-color: rgb(31 41 55);
  color: rgb(209 213 219);
}

.doc-callout {
  margin-top: 1.25rem;
  display: flex;
  gap: 0.75rem;
  border-radius: 0.5rem;
  border: 1px solid rgb(199 210 254);
  background: rgb(238 242 255);
  padding: 1rem;
  font-size: 0.875rem;
  font-weight: 700;
  line-height: 1.6;
  color: rgb(67 56 202);
}

.dark .doc-callout {
  border-color: rgb(49 46 129);
  background: rgb(49 46 129 / 0.22);
  color: rgb(199 210 254);
}
</style>
