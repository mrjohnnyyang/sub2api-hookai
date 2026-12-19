import { beforeEach, describe, expect, it, vi } from 'vitest'

const { post } = vi.hoisted(() => ({
  post: vi.fn(),
}))

vi.mock('@/api/client', () => ({
  apiClient: {
    post,
  },
}))

import { importData } from '@/api/admin/accounts'
import type { AdminDataPayload, AdminDataImportResult } from '@/types'

describe('admin accounts api', () => {
  beforeEach(() => {
    post.mockReset()
  })

  it('uses an extended timeout for bulk account data import', async () => {
    const payload: AdminDataPayload = {
      exported_at: '2026-07-07T01:01:58.053Z',
      proxies: [],
      accounts: [],
    }
    const response: AdminDataImportResult = {
      proxy_created: 0,
      proxy_reused: 0,
      proxy_failed: 0,
      account_created: 0,
      account_failed: 0,
    }
    post.mockResolvedValue({ data: response })

    const result = await importData({
      data: payload,
      skip_default_group_bind: true,
      target_platform: 'openai',
    })

    expect(post).toHaveBeenCalledWith(
      '/admin/accounts/data',
      {
        data: payload,
        skip_default_group_bind: true,
        target_group_id: undefined,
        target_group_name: undefined,
        target_group_names: undefined,
        target_platform: 'openai',
      },
      {
        timeout: 300000,
      }
    )
    expect(result).toEqual(response)
  })

  it('passes target group names for scoped account data import', async () => {
    const payload: AdminDataPayload = {
      exported_at: '2026-07-07T01:01:58.053Z',
      proxies: [],
      accounts: [],
    }
    const response: AdminDataImportResult = {
      proxy_created: 0,
      proxy_reused: 0,
      proxy_failed: 0,
      account_created: 1,
      account_failed: 0,
    }
    post.mockResolvedValue({ data: response })

    await importData({
      data: payload,
      skip_default_group_bind: true,
      target_group_names: ['GPT 满血号池', '自用'],
    })

    expect(post).toHaveBeenCalledWith(
      '/admin/accounts/data',
      {
        data: payload,
        skip_default_group_bind: true,
        target_group_id: undefined,
        target_group_name: undefined,
        target_group_names: ['GPT 满血号池', '自用'],
        target_platform: undefined,
      },
      {
        timeout: 300000,
      }
    )
  })
})
