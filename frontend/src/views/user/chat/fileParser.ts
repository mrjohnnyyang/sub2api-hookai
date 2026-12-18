import type { ChatAttachment, ChatSession } from './types'

export const ACCEPTED_FILE_EXTENSIONS = [
  'image/*',
  '.pdf',
  '.docx',
  '.xlsx',
  '.xls',
  '.csv',
  '.txt',
  '.md',
  '.markdown',
  '.json',
  '.yaml',
  '.yml',
  '.xml',
  '.html',
  '.htm',
  '.svg',
  '.css',
  '.scss',
  '.js',
  '.mjs',
  '.cjs',
  '.ts',
  '.tsx',
  '.jsx',
  '.vue',
  '.py',
  '.go',
  '.rs',
  '.java',
  '.kt',
  '.swift',
  '.c',
  '.cpp',
  '.h',
  '.hpp',
  '.cs',
  '.php',
  '.rb',
  '.sh',
  '.zsh',
  '.sql',
  '.toml',
  '.ini',
  '.conf',
  '.env',
  '.log',
].join(',')

const MAX_TEXT_CHARS = 60_000
const MAX_PDF_PAGES = 60

const TEXT_EXTENSIONS = new Set([
  'txt', 'md', 'markdown', 'csv', 'json', 'yaml', 'yml', 'xml',
  'html', 'htm', 'svg', 'css', 'scss', 'less',
  'js', 'mjs', 'cjs', 'ts', 'tsx', 'jsx', 'vue',
  'py', 'go', 'rs', 'java', 'kt', 'swift', 'c', 'cpp', 'h', 'hpp',
  'cs', 'php', 'rb', 'sh', 'bash', 'zsh', 'sql',
  'toml', 'ini', 'conf', 'cfg', 'env', 'log', 'dockerfile',
])

function getExt(name: string): string {
  const idx = name.lastIndexOf('.')
  if (idx < 0) return ''
  return name.slice(idx + 1).toLowerCase()
}

function clampText(raw: string): { text: string; truncated: boolean } {
  const cleaned = raw.replace(/\r\n/g, '\n').trim()
  if (cleaned.length <= MAX_TEXT_CHARS) {
    return { text: cleaned, truncated: false }
  }
  return {
    text: cleaned.slice(0, MAX_TEXT_CHARS) + `\n\n[... 内容过长，已自动截取前 ${MAX_TEXT_CHARS.toLocaleString()} 字符 ...]`,
    truncated: true,
  }
}

export function formatFileSize(bytes?: number): string {
  if (!bytes || bytes <= 0) return ''
  if (bytes < 1024) return `${bytes} B`
  if (bytes < 1024 * 1024) return `${(bytes / 1024).toFixed(1)} KB`
  return `${(bytes / (1024 * 1024)).toFixed(1)} MB`
}

function readAsDataUrl(file: File): Promise<string> {
  return new Promise((resolve, reject) => {
    const reader = new FileReader()
    reader.onload = () => resolve(String(reader.result || ''))
    reader.onerror = () => reject(new Error(`无法读取文件：${file.name}`))
    reader.readAsDataURL(file)
  })
}

async function parsePdfFile(file: File): Promise<{ text: string; pageCount: number; truncated: boolean }> {
  const pdfjs = await import('pdfjs-dist')
  if (!pdfjs.GlobalWorkerOptions.workerSrc) {
    pdfjs.GlobalWorkerOptions.workerSrc = new URL(
      'pdfjs-dist/build/pdf.worker.min.mjs',
      import.meta.url
    ).toString()
  }
  const buffer = await file.arrayBuffer()
  const loadingTask = pdfjs.getDocument({ data: new Uint8Array(buffer) })
  const doc = await loadingTask.promise
  const totalPages = doc.numPages
  const limit = Math.min(totalPages, MAX_PDF_PAGES)
  const parts: string[] = []
  for (let p = 1; p <= limit; p++) {
    const page = await doc.getPage(p)
    const content = await page.getTextContent()
    const line = content.items
      .map((item) => ('str' in item ? String(item.str) : ''))
      .join(' ')
      .replace(/\s+/g, ' ')
      .trim()
    if (line) {
      parts.push(`--- Page ${p} ---\n${line}`)
    }
  }
  const merged = parts.join('\n\n')
  const clamped = clampText(merged || '（PDF 中未提取到可选中文本，可能是纯扫描件，请截图以图片形式上传）')
  return {
    text: clamped.text,
    pageCount: totalPages,
    truncated: clamped.truncated || totalPages > MAX_PDF_PAGES,
  }
}

async function parseDocxFile(file: File): Promise<{ text: string; truncated: boolean }> {
  const mammoth = await import('mammoth/mammoth.browser')
  const arrayBuffer = await file.arrayBuffer()
  const result = await mammoth.extractRawText({ arrayBuffer })
  const clamped = clampText(result?.value || '')
  return clamped
}

async function parseExcelFile(file: File): Promise<{ text: string; sheetCount: number; truncated: boolean }> {
  const XLSX = await import('xlsx')
  const arrayBuffer = await file.arrayBuffer()
  const wb = XLSX.read(arrayBuffer, { type: 'array' })
  const sheetNames = wb.SheetNames || []
  const parts: string[] = []
  for (const name of sheetNames.slice(0, 12)) {
    const sheet = wb.Sheets[name]
    if (!sheet) continue
    const csv = XLSX.utils.sheet_to_csv(sheet, { blankrows: false }).trim()
    if (csv) {
      parts.push(`### Sheet: ${name}\n${csv}`)
    }
  }
  const clamped = clampText(parts.join('\n\n') || '（工作簿为空）')
  return {
    text: clamped.text,
    sheetCount: sheetNames.length,
    truncated: clamped.truncated,
  }
}

export async function parseAttachmentFile(
  file: File,
  idFactory: (prefix?: string) => string
): Promise<ChatAttachment> {
  const ext = getExt(file.name)

  // Images
  if (file.type.startsWith('image/') && ext !== 'svg') {
    const dataUrl = await readAsDataUrl(file)
    return {
      id: idFactory('att'),
      name: file.name || 'image.png',
      mimeType: file.type || 'image/png',
      dataUrl,
      kind: 'image',
      sizeBytes: file.size,
    }
  }

  // PDF
  if (ext === 'pdf' || file.type === 'application/pdf') {
    const parsed = await parsePdfFile(file)
    return {
      id: idFactory('att'),
      name: file.name,
      mimeType: 'application/pdf',
      dataUrl: '',
      kind: 'file',
      textContent: parsed.text,
      sizeBytes: file.size,
      pageCount: parsed.pageCount,
      truncated: parsed.truncated,
    }
  }

  // Word .docx
  if (
    ext === 'docx' ||
    file.type === 'application/vnd.openxmlformats-officedocument.wordprocessingml.document'
  ) {
    const parsed = await parseDocxFile(file)
    return {
      id: idFactory('att'),
      name: file.name,
      mimeType: 'application/vnd.openxmlformats-officedocument.wordprocessingml.document',
      dataUrl: '',
      kind: 'file',
      textContent: parsed.text,
      sizeBytes: file.size,
      truncated: parsed.truncated,
    }
  }

  // Excel .xlsx / .xls
  if (
    ext === 'xlsx' ||
    ext === 'xls' ||
    file.type.includes('spreadsheet') ||
    file.type.includes('excel')
  ) {
    const parsed = await parseExcelFile(file)
    return {
      id: idFactory('att'),
      name: file.name,
      mimeType: file.type || 'application/vnd.openxmlformats-officedocument.spreadsheetml.sheet',
      dataUrl: '',
      kind: 'file',
      textContent: parsed.text,
      sizeBytes: file.size,
      sheetCount: parsed.sheetCount,
      truncated: parsed.truncated,
    }
  }

  // Plain text / code / csv / md / svg
  if (file.type.startsWith('text/') || TEXT_EXTENSIONS.has(ext) || file.type === 'application/json') {
    const raw = await file.text()
    const clamped = clampText(raw)
    return {
      id: idFactory('att'),
      name: file.name,
      mimeType: file.type || 'text/plain',
      dataUrl: '',
      kind: 'file',
      textContent: clamped.text,
      sizeBytes: file.size,
      truncated: clamped.truncated,
    }
  }

  throw new Error(`暂不支持该文件格式：${file.name}（支持图片、PDF、Word .docx、Excel .xlsx/.xls、CSV、Markdown 及常见代码文件）`)
}

export function isImageAttachment(att: ChatAttachment): boolean {
  if (att.kind) return att.kind === 'image'
  return Boolean(att.dataUrl && att.mimeType.startsWith('image/'))
}

export function formatFileAttachmentsForPrompt(attachments?: ChatAttachment[]): string {
  if (!attachments?.length) return ''
  const docs = attachments.filter((a) => !isImageAttachment(a) && a.textContent)
  if (!docs.length) return ''
  return docs
    .map((d) => {
      const meta: string[] = []
      if (d.pageCount) meta.push(`${d.pageCount} 页`)
      if (d.sheetCount) meta.push(`${d.sheetCount} 个工作表`)
      if (d.truncated) meta.push('已截取前段')
      const header = meta.length ? `${d.name} (${meta.join(', ')})` : d.name
      return `<attached_file name="${header}">\n${d.textContent}\n</attached_file>`
    })
    .join('\n\n')
}

export function sessionToMarkdown(session: ChatSession): string {
  const lines: string[] = [
    `# ${session.title || '对话记录'}`,
    '',
    `- 导出时间：${new Date().toLocaleString()}`,
    `- 模式：${session.mode}`,
    `- 模型：${session.model || '-'}`,
    '',
    '---',
    '',
  ]

  for (const msg of session.messages) {
    const roleTitle = msg.role === 'user' ? '## 👤 用户' : `## 🤖 助手${msg.model ? ` (${msg.model})` : ''}`
    lines.push(roleTitle, '')

    if (msg.attachments?.length) {
      lines.push(
        `> 附件：${msg.attachments.map((a) => a.name).join('、')}`,
        ''
      )
    }

    if (msg.reasoning) {
      lines.push('<details><summary>思考过程</summary>', '', msg.reasoning, '', '</details>', '')
    }

    if (msg.content) {
      lines.push(msg.content, '')
    }

    if (msg.pptDeck) {
      lines.push(`### 📊 PPT：${msg.pptDeck.title}（${msg.pptDeck.slides.length} 页）`, '')
      msg.pptDeck.slides.forEach((s, idx) => {
        lines.push(`#### 第 ${idx + 1} 页 · ${s.title}`)
        if (s.subtitle) lines.push(`*${s.subtitle}*`)
        if (s.bullets?.length) {
          s.bullets.forEach((b) => lines.push(`- ${b}`))
        }
        if (s.leftBullets?.length || s.rightBullets?.length) {
          if (s.leftTitle) lines.push(`**${s.leftTitle}**`)
          ;(s.leftBullets || []).forEach((b) => lines.push(`- ${b}`))
          if (s.rightTitle) lines.push(`**${s.rightTitle}**`)
          ;(s.rightBullets || []).forEach((b) => lines.push(`- ${b}`))
        }
        if (s.metrics?.length) {
          s.metrics.forEach((m) => lines.push(`- **${m.value}** ${m.label}${m.desc ? `：${m.desc}` : ''}`))
        }
        if (s.notes) lines.push(`> 备注：${s.notes}`)
        lines.push('')
      })
    }

    if (msg.generatedImages?.length) {
      lines.push(`> 已生成 ${msg.generatedImages.length} 张图片（${msg.generatedImages.map((i) => `${i.model} ${i.size}`).join(', ')}）`, '')
    }

    lines.push('---', '')
  }

  return lines.join('\n')
}
