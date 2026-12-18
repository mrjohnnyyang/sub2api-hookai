const DEVICE_FINGERPRINT_KEY = 'sub2api_device_fingerprint'

function randomHex(bytes = 16): string {
  const values = new Uint8Array(bytes)
  if (typeof crypto !== 'undefined' && crypto.getRandomValues) {
    crypto.getRandomValues(values)
  } else {
    for (let i = 0; i < values.length; i += 1) {
      values[i] = Math.floor(Math.random() * 256)
    }
  }
  return Array.from(values, (value) => value.toString(16).padStart(2, '0')).join('')
}

export function getDeviceFingerprint(): string {
  if (typeof window === 'undefined') {
    return ''
  }

  const existing = window.localStorage.getItem(DEVICE_FINGERPRINT_KEY)
  if (existing && /^[a-z0-9_-]{16,128}$/i.test(existing)) {
    return existing
  }

  const created = `df_${randomHex(24)}`
  window.localStorage.setItem(DEVICE_FINGERPRINT_KEY, created)
  return created
}
