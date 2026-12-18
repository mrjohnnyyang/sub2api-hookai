import { describe, expect, it } from 'vitest'

import en from '../locales/en'
import zh from '../locales/zh'

const requiredKeys = [
  'keys.accessGuide.label',
  'keys.accessGuide.title',
  'keys.accessGuide.description',
  'keys.accessGuide.recharge',
  'keys.accessGuide.docs',
  'keys.accessGuide.imageAlt',
  'keys.accessGuide.imageCaption',
  'keys.accessGuide.steps.create.title',
  'keys.accessGuide.steps.create.desc',
  'keys.accessGuide.steps.copy.title',
  'keys.accessGuide.steps.copy.desc',
  'keys.accessGuide.steps.switch.title',
  'keys.accessGuide.steps.switch.desc'
]

function readLocaleValue(locale: Record<string, any>, key: string): unknown {
  return key.split('.').reduce<unknown>((current, segment) => {
    if (!current || typeof current !== 'object') return undefined
    return (current as Record<string, unknown>)[segment]
  }, locale)
}

describe('user keys locale keys', () => {
  for (const key of requiredKeys) {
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
