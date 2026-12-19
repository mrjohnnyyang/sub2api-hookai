import { Marked, type Tokens } from 'marked'
import DOMPurify from 'dompurify'
import hljs from 'highlight.js/lib/core'
import katex from 'katex'
import 'katex/dist/katex.min.css'

import langJs from 'highlight.js/lib/languages/javascript'
import langTs from 'highlight.js/lib/languages/typescript'
import langPy from 'highlight.js/lib/languages/python'
import langGo from 'highlight.js/lib/languages/go'
import langBash from 'highlight.js/lib/languages/bash'
import langShell from 'highlight.js/lib/languages/shell'
import langJson from 'highlight.js/lib/languages/json'
import langYaml from 'highlight.js/lib/languages/yaml'
import langSql from 'highlight.js/lib/languages/sql'
import langXml from 'highlight.js/lib/languages/xml'
import langCss from 'highlight.js/lib/languages/css'
import langScss from 'highlight.js/lib/languages/scss'
import langJava from 'highlight.js/lib/languages/java'
import langC from 'highlight.js/lib/languages/c'
import langCpp from 'highlight.js/lib/languages/cpp'
import langCsharp from 'highlight.js/lib/languages/csharp'
import langRust from 'highlight.js/lib/languages/rust'
import langPhp from 'highlight.js/lib/languages/php'
import langRuby from 'highlight.js/lib/languages/ruby'
import langSwift from 'highlight.js/lib/languages/swift'
import langKotlin from 'highlight.js/lib/languages/kotlin'
import langDocker from 'highlight.js/lib/languages/dockerfile'
import langNginx from 'highlight.js/lib/languages/nginx'
import langMd from 'highlight.js/lib/languages/markdown'
import langDiff from 'highlight.js/lib/languages/diff'
import langIni from 'highlight.js/lib/languages/ini'
import langPlain from 'highlight.js/lib/languages/plaintext'

hljs.registerLanguage('javascript', langJs)
hljs.registerLanguage('js', langJs)
hljs.registerLanguage('jsx', langJs)
hljs.registerLanguage('typescript', langTs)
hljs.registerLanguage('ts', langTs)
hljs.registerLanguage('tsx', langTs)
hljs.registerLanguage('python', langPy)
hljs.registerLanguage('py', langPy)
hljs.registerLanguage('go', langGo)
hljs.registerLanguage('golang', langGo)
hljs.registerLanguage('bash', langBash)
hljs.registerLanguage('sh', langBash)
hljs.registerLanguage('zsh', langBash)
hljs.registerLanguage('shell', langShell)
hljs.registerLanguage('json', langJson)
hljs.registerLanguage('yaml', langYaml)
hljs.registerLanguage('yml', langYaml)
hljs.registerLanguage('sql', langSql)
hljs.registerLanguage('xml', langXml)
hljs.registerLanguage('html', langXml)
hljs.registerLanguage('htm', langXml)
hljs.registerLanguage('svg', langXml)
hljs.registerLanguage('vue', langXml)
hljs.registerLanguage('css', langCss)
hljs.registerLanguage('scss', langScss)
hljs.registerLanguage('java', langJava)
hljs.registerLanguage('c', langC)
hljs.registerLanguage('cpp', langCpp)
hljs.registerLanguage('c++', langCpp)
hljs.registerLanguage('csharp', langCsharp)
hljs.registerLanguage('cs', langCsharp)
hljs.registerLanguage('rust', langRust)
hljs.registerLanguage('rs', langRust)
hljs.registerLanguage('php', langPhp)
hljs.registerLanguage('ruby', langRuby)
hljs.registerLanguage('rb', langRuby)
hljs.registerLanguage('swift', langSwift)
hljs.registerLanguage('kotlin', langKotlin)
hljs.registerLanguage('kt', langKotlin)
hljs.registerLanguage('dockerfile', langDocker)
hljs.registerLanguage('docker', langDocker)
hljs.registerLanguage('nginx', langNginx)
hljs.registerLanguage('markdown', langMd)
hljs.registerLanguage('md', langMd)
hljs.registerLanguage('diff', langDiff)
hljs.registerLanguage('ini', langIni)
hljs.registerLanguage('toml', langIni)
hljs.registerLanguage('plaintext', langPlain)
hljs.registerLanguage('text', langPlain)

const PREVIEWABLE_LANGS = new Set(['html', 'htm', 'svg', 'mermaid'])

function escapeHtml(raw: string): string {
  return raw
    .replace(/&/g, '&amp;')
    .replace(/</g, '&lt;')
    .replace(/>/g, '&gt;')
    .replace(/"/g, '&quot;')
    .replace(/'/g, '&#39;')
}

function highlightCode(code: string, lang: string): string {
  const norm = lang.toLowerCase()
  try {
    if (norm && norm !== 'mermaid' && hljs.getLanguage(norm)) {
      return hljs.highlight(code, { language: norm, ignoreIllegals: true }).value
    }
  } catch {
    // fallback to escaped plain text
  }
  return escapeHtml(code)
}

const renderer = {
  code(token: Tokens.Code): string {
    const rawLang = (token.lang || 'text').trim().split(/\s+/)[0] || 'text'
    const lang = rawLang.toLowerCase()
    const encoded = encodeURIComponent(token.text)
    const highlighted = highlightCode(token.text, lang)
    const isPreviewable = PREVIEWABLE_LANGS.has(lang)

    const previewBtn = isPreviewable
      ? `<button type="button" data-preview-code="${encoded}" data-preview-lang="${escapeHtml(lang)}" class="chat-preview-code-btn inline-flex items-center gap-1 rounded bg-primary-600/90 px-2.5 py-0.5 text-xs font-medium text-white transition hover:bg-primary-500">▶ 实时预览</button>`
      : ''

    const mermaidMount =
      lang === 'mermaid'
        ? `<div class="chat-mermaid-stage border-b border-gray-800 bg-white p-4 text-gray-800 dark:bg-dark-900 dark:text-dark-100" data-mermaid-source="${encoded}"><div class="text-xs text-gray-400">正在渲染 Mermaid 图表…</div></div>`
        : ''

    return (
      `<div class="chat-code-block my-3 overflow-hidden rounded-xl border border-gray-200 bg-[#0d1117] text-gray-100 dark:border-dark-700">` +
      `<div class="flex items-center justify-between gap-2 border-b border-gray-800 bg-[#161b22] px-3.5 py-1.5 text-xs text-gray-400">` +
      `<span class="font-mono uppercase tracking-wide">${escapeHtml(rawLang)}</span>` +
      `<div class="flex items-center gap-1.5">` +
      previewBtn +
      `<button type="button" data-copy-code="${encoded}" class="chat-copy-code-btn inline-flex items-center gap-1 rounded px-2 py-0.5 text-xs text-gray-300 transition hover:bg-gray-800 hover:text-white">复制代码</button>` +
      `</div>` +
      `</div>` +
      mermaidMount +
      `<pre class="overflow-x-auto p-3.5 text-[13px] leading-relaxed"><code class="hljs font-mono">${highlighted}</code></pre>` +
      `</div>`
    )
  },
  link(token: Tokens.Link): string {
    const href = token.href || ''
    const safeHref = /^https?:\/\//i.test(href) || href.startsWith('/') ? href : '#'
    const text = token.text || safeHref
    return `<a href="${escapeHtml(safeHref)}" target="_blank" rel="noopener noreferrer" class="text-primary-600 underline decoration-primary-400/50 underline-offset-2 hover:text-primary-700 dark:text-primary-400">${escapeHtml(text)}</a>`
  },
}

const md = new Marked({
  gfm: true,
  breaks: true,
  renderer,
})

function looksLikePlainCurrency(expr: string): boolean {
  // e.g. "$50 and $100" or "$100 美元" where inner text starts with number + natural prose
  return /^\d[\d,]*(?:\.\d+)?\s+[^+\-*/=^_<>\\|()[\]{}]/.test(expr.trim())
}

function renderKatexSafe(expr: string, displayMode: boolean): string {
  try {
    const html = katex.renderToString(expr.trim(), {
      displayMode,
      throwOnError: false,
      strict: false,
      trust: false,
    })
    return displayMode
      ? `<div class="chat-math-block my-3 overflow-x-auto py-1 text-center">${html}</div>`
      : `<span class="chat-math-inline">${html}</span>`
  } catch {
    return escapeHtml(expr)
  }
}

function preprocessMath(source: string): { processed: string; mathMap: Map<string, string> } {
  const codePlaceholders = new Map<string, string>()
  let codeIdx = 0

  // 1. Protect fenced code blocks & inline code so shell vars like $HOME are never touched
  let work = source.replace(/(```[\s\S]*?```|~~~[\s\S]*?~~~|`[^`\n]+`)/g, (m) => {
    const token = `@@CHAT_CODE_HOLD_${codeIdx++}@@`
    codePlaceholders.set(token, m)
    return token
  })

  const mathMap = new Map<string, string>()
  let mathIdx = 0
  const stashMath = (expr: string, displayMode: boolean): string => {
    const token = `CHATMATHTOKEN${mathIdx++}END`
    mathMap.set(token, renderKatexSafe(expr, displayMode))
    return displayMode ? `\n\n${token}\n\n` : token
  }

  // 2. Display math: $$...$$ and \[...\]
  work = work.replace(/\$\$([\s\S]+?)\$\$/g, (_, expr: string) => stashMath(expr, true))
  work = work.replace(/\\\[([\s\S]+?)\\\]/g, (_, expr: string) => stashMath(expr, true))

  // 3. Inline math: \(...\) and smart $...$
  work = work.replace(/\\\(([^)\n]+?(?:\)[^)\n]*?)*?)\\\)/g, (_, expr: string) => stashMath(expr, false))
  work = work.replace(/(?<![\\$\w])\$(?!\s)([^$\n]+?)(?<!\s)\$(?![\w$])/g, (full, expr: string) => {
    if (looksLikePlainCurrency(expr)) return full
    return stashMath(expr, false)
  })

  // 4. Restore protected code blocks
  for (const [token, original] of codePlaceholders) {
    work = work.split(token).join(original)
  }

  return { processed: work, mathMap }
}

export function renderMarkdown(source: string): string {
  if (!source) return ''
  const hasMathHint = source.includes('$') || source.includes('\\(') || source.includes('\\[')
  let work = source
  let mathMap: Map<string, string> | null = null

  if (hasMathHint) {
    const res = preprocessMath(source)
    work = res.processed
    mathMap = res.mathMap
  }

  const rawHtml = md.parse(work) as string
  let sanitized = DOMPurify.sanitize(rawHtml, {
    ADD_ATTR: ['target', 'rel', 'data-copy-code', 'data-preview-code', 'data-preview-lang', 'data-mermaid-source'],
  })

  // Re-inject trusted KaTeX output (generated with trust: false)
  if (mathMap && mathMap.size > 0) {
    for (const [token, katexHtml] of mathMap) {
      sanitized = sanitized.split(token).join(katexHtml)
    }
  }

  return sanitized
}

// Bounded LRU cache so historical messages do O(1) lookup while streaming
const RENDER_CACHE_MAX = 300
const renderCache = new Map<string, string>()

export function renderMarkdownCached(cacheId: string, source: string): string {
  if (!source) return ''
  const key = `${cacheId}:${source.length}:${source.slice(-32)}`
  const hit = renderCache.get(key)
  if (hit !== undefined) return hit
  const html = renderMarkdown(source)
  renderCache.set(key, html)
  if (renderCache.size > RENDER_CACHE_MAX) {
    const firstKey = renderCache.keys().next().value
    if (firstKey !== undefined) renderCache.delete(firstKey)
  }
  return html
}

let mermaidPromise: Promise<typeof import('mermaid')['default']> | null = null
let mermaidUid = 0

async function getMermaid(isDark: boolean) {
  if (!mermaidPromise) {
    mermaidPromise = import('mermaid').then((m) => m.default)
  }
  const mermaid = await mermaidPromise
  mermaid.initialize({
    startOnLoad: false,
    securityLevel: 'strict',
    theme: isDark ? 'dark' : 'default',
  })
  return mermaid
}

export async function renderMermaidInContainer(root: HTMLElement | null): Promise<void> {
  if (!root) return
  const hosts = Array.from(root.querySelectorAll<HTMLElement>('.chat-mermaid-stage[data-mermaid-source]'))
  if (!hosts.length) return

  const isDark = document.documentElement.classList.contains('dark')
  const mermaid = await getMermaid(isDark)

  for (const host of hosts) {
    const encoded = host.getAttribute('data-mermaid-source') || ''
    if (!encoded) continue
    const sig = `${isDark ? 'd' : 'l'}:${encoded}`
    if (host.getAttribute('data-mermaid-rendered') === sig) continue

    const code = decodeURIComponent(encoded).trim()
    if (!code) continue
    try {
      const id = `chat-mmd-${Date.now()}-${mermaidUid++}`
      const { svg } = await mermaid.render(id, code)
      host.innerHTML = `<div class="flex justify-center overflow-x-auto">${svg}</div>`
      host.setAttribute('data-mermaid-rendered', sig)
    } catch {
      host.innerHTML = `<div class="text-xs text-amber-600 dark:text-amber-400">Mermaid 语法暂未完成或格式有误，可点击右上角「实时预览」排查。</div>`
    }
  }
}
