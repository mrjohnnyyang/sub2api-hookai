import { describe, expect, it } from 'vitest'

import en from '../locales/en'
import zh from '../locales/zh'

const registerAuthKeys = [
  'auth.nicknameLabel',
  'auth.nicknamePlaceholder',
  'auth.nicknameRequired',
  'auth.serviceRegionNotice',
  'auth.regionalConsentPrefix',
  'auth.termsOfService',
  'auth.regionalConsentSeparator',
  'auth.privacyPolicy',
  'auth.regionalConsentAnd',
  'auth.disclaimer',
  'auth.regionalConsentSuffix',
  'auth.regionalConsentRequired'
]

function readLocaleValue(locale: Record<string, unknown>, key: string): unknown {
  return key.split('.').reduce<unknown>((current, segment) => {
    if (!current || typeof current !== 'object') return undefined
    return (current as Record<string, unknown>)[segment]
  }, locale)
}

describe('register auth locale keys', () => {
  for (const key of registerAuthKeys) {
    it(`zh and en provide ${key}`, () => {
      for (const locale of [zh, en]) {
        const value = readLocaleValue(locale, key)
        expect(typeof value).toBe('string')
        expect(value).not.toBe('')
        expect(value).not.toBe(key)
      }
    })
  }
})
