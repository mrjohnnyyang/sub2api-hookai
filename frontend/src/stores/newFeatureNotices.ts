import { defineStore } from 'pinia'
import { ref } from 'vue'

const STORAGE_PREFIX = 'sub2api:new-feature-notices:v1:'

export const useNewFeatureNoticeStore = defineStore('newFeatureNotices', () => {
  const dismissedByUser = ref<Record<string, string[]>>({})
  const loadedUsers = ref<Record<string, true>>({})

  function userKey(userId: number): string {
    return String(userId)
  }

  function ensureLoaded(userId: number): string {
    const key = userKey(userId)
    if (loadedUsers.value[key]) return key

    let dismissed: string[] = []
    try {
      const raw = localStorage.getItem(`${STORAGE_PREFIX}${key}`)
      const parsed: unknown = raw ? JSON.parse(raw) : []
      if (Array.isArray(parsed)) {
        dismissed = parsed.filter((id): id is string => typeof id === 'string')
      }
    } catch {
      // A malformed or unavailable local preference must not hide new notices.
    }

    dismissedByUser.value = { ...dismissedByUser.value, [key]: dismissed }
    loadedUsers.value = { ...loadedUsers.value, [key]: true }
    return key
  }

  function isDismissed(userId: number | null | undefined, noticeId: string): boolean {
    if (userId == null || !noticeId) return false
    const key = ensureLoaded(userId)
    return dismissedByUser.value[key]?.includes(noticeId) ?? false
  }

  function loadUser(userId: number | null | undefined): void {
    if (userId != null) ensureLoaded(userId)
  }

  function dismiss(userId: number | null | undefined, noticeId: string): void {
    if (userId == null || !noticeId || isDismissed(userId, noticeId)) return
    const key = userKey(userId)
    const dismissed = [...(dismissedByUser.value[key] ?? []), noticeId]
    dismissedByUser.value = { ...dismissedByUser.value, [key]: dismissed }

    try {
      localStorage.setItem(`${STORAGE_PREFIX}${key}`, JSON.stringify(dismissed))
    } catch {
      // The current session still hides the notice if persistence is unavailable.
    }
  }

  function dismissAll(userId: number | null | undefined, noticeIds: readonly string[]): void {
    if (userId == null || !noticeIds.length) return
    const key = ensureLoaded(userId)
    const set = new Set(dismissedByUser.value[key] ?? [])
    let changed = false
    for (const id of noticeIds) {
      if (id && !set.has(id)) {
        set.add(id)
        changed = true
      }
    }
    if (!changed) return
    const dismissed = Array.from(set)
    dismissedByUser.value = { ...dismissedByUser.value, [key]: dismissed }
    try {
      localStorage.setItem(`${STORAGE_PREFIX}${key}`, JSON.stringify(dismissed))
    } catch {
      // ignore storage errors
    }
  }

  function countUndismissed(userId: number | null | undefined, noticeIds: readonly string[]): number {
    if (userId == null || !noticeIds.length) return 0
    const key = ensureLoaded(userId)
    const set = new Set(dismissedByUser.value[key] ?? [])
    return noticeIds.reduce((acc, id) => (id && !set.has(id) ? acc + 1 : acc), 0)
  }

  return { isDismissed, loadUser, dismiss, dismissAll, countUndismissed }
})
