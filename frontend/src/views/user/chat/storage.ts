import type { ChatSession, PromptPreset } from './types'

const DB_NAME = 'hookai_chat_studio_v1'
const STORE_NAME = 'sessions'
const DB_VERSION = 1

let dbPromise: Promise<IDBDatabase | null> | null = null

function openDB(): Promise<IDBDatabase | null> {
  if (typeof indexedDB === 'undefined') return Promise.resolve(null)
  if (!dbPromise) {
    dbPromise = new Promise((resolve) => {
      try {
        const req = indexedDB.open(DB_NAME, DB_VERSION)
        req.onupgradeneeded = () => {
          const db = req.result
          if (!db.objectStoreNames.contains(STORE_NAME)) {
            db.createObjectStore(STORE_NAME, { keyPath: 'storageKey' })
          }
        }
        req.onsuccess = () => resolve(req.result)
        req.onerror = () => resolve(null)
      } catch {
        resolve(null)
      }
    })
  }
  return dbPromise
}

function makeKey(userId: number | string, sessionId: string): string {
  return `${userId}:${sessionId}`
}

export function sortSessions(list: ChatSession[]): ChatSession[] {
  return [...list].sort((a, b) => {
    const pa = a.pinned ? 1 : 0
    const pb = b.pinned ? 1 : 0
    if (pa !== pb) return pb - pa
    return b.updatedAt - a.updatedAt
  })
}

export async function loadSessions(userId: number | string): Promise<ChatSession[]> {
  const db = await openDB()
  if (!db) return []
  const prefix = `${userId}:`
  return new Promise((resolve) => {
    try {
      const tx = db.transaction(STORE_NAME, 'readonly')
      const req = tx.objectStore(STORE_NAME).getAll()
      req.onsuccess = () => {
        const rows = (req.result || []) as Array<{ storageKey: string; session: ChatSession }>
        const list = rows
          .filter((r) => typeof r.storageKey === 'string' && r.storageKey.startsWith(prefix) && r.session)
          .map((r) => r.session)
        resolve(sortSessions(list))
      }
      req.onerror = () => resolve([])
    } catch {
      resolve([])
    }
  })
}

export async function saveSession(userId: number | string, session: ChatSession): Promise<void> {
  const db = await openDB()
  if (!db) return
  const plain: ChatSession = JSON.parse(JSON.stringify(session))
  return new Promise((resolve) => {
    try {
      const tx = db.transaction(STORE_NAME, 'readwrite')
      tx.objectStore(STORE_NAME).put({
        storageKey: makeKey(userId, plain.id),
        session: plain,
      })
      tx.oncomplete = () => resolve()
      tx.onerror = () => resolve()
    } catch {
      resolve()
    }
  })
}

export async function deleteSession(userId: number | string, sessionId: string): Promise<void> {
  const db = await openDB()
  if (!db) return
  return new Promise((resolve) => {
    try {
      const tx = db.transaction(STORE_NAME, 'readwrite')
      tx.objectStore(STORE_NAME).delete(makeKey(userId, sessionId))
      tx.oncomplete = () => resolve()
      tx.onerror = () => resolve()
    } catch {
      resolve()
    }
  })
}

function presetsStorageKey(userId: number | string): string {
  return `hookai_chat_prompt_presets_v1:${userId}`
}

export function loadCustomPresets(userId: number | string): PromptPreset[] {
  try {
    const raw = localStorage.getItem(presetsStorageKey(userId))
    if (!raw) return []
    const parsed = JSON.parse(raw)
    if (!Array.isArray(parsed)) return []
    return parsed.filter(
      (item): item is PromptPreset =>
        Boolean(item && typeof item.id === 'string' && typeof item.title === 'string' && typeof item.prompt === 'string')
    )
  } catch {
    return []
  }
}

export function saveCustomPresets(userId: number | string, presets: PromptPreset[]): void {
  try {
    localStorage.setItem(presetsStorageKey(userId), JSON.stringify(presets))
  } catch {
    // ignore quota errors
  }
}
