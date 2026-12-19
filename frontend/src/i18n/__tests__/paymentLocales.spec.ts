import { describe, expect, it } from 'vitest'

import en from '../locales/en'
import zh from '../locales/zh'

const requiredKeys = [
  'payment.activeSubscription',
  'payment.activeTimeCards',
  'payment.actualPay',
  'payment.amountLabel',
  'payment.amountNoMethod',
  'payment.amountTooHigh',
  'payment.amountTooLow',
  'payment.balanceRechargeNotice',
  'payment.balanceRechargeNoticeTitle',
  'payment.businessDaysOnly',
  'payment.createOrder',
  'payment.creditedBalance',
  'payment.currentBalance',
  'payment.customAmount',
  'payment.days',
  'payment.discountBadge',
  'payment.errors.cancelRateLimited',
  'payment.errors.mobilePaymentFallbackToQr',
  'payment.errors.tooManyPending',
  'payment.estimatedExpiry',
  'payment.expiresAt',
  'payment.fee',
  'payment.groupFallback',
  'payment.inviteDiscount',
  'payment.inviteDiscountHint',
  'payment.noPlans',
  'payment.notAvailable',
  'payment.packageOriginalPrice',
  'payment.packageTitle',
  'payment.paymentAmount',
  'payment.perMonth',
  'payment.perYear',
  'payment.planCard.dailyLimit',
  'payment.planCard.monthlyLimit',
  'payment.planCard.peakRate',
  'payment.planCard.quota',
  'payment.planCard.rate',
  'payment.planCard.unlimited',
  'payment.planCard.weeklyLimit',
  'payment.qr.cancelled',
  'payment.rechargeAccount',
  'payment.rechargeRatePreview',
  'payment.result.failed',
  'payment.selectPlan',
  'payment.tabSubscribe',
  'payment.tabTopUp',
  'payment.timeCard',
  'payment.validForBusinessDays',
  'payment.validForDays',
  'payment.validForHours',
  'payment.validForMonths'
]

function readLocaleValue(locale: Record<string, any>, key: string): unknown {
  return key.split('.').reduce<unknown>((current, segment) => {
    if (!current || typeof current !== 'object') return undefined
    return (current as Record<string, unknown>)[segment]
  }, locale)
}

describe('payment locale keys', () => {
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
