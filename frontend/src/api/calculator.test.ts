import { afterEach, describe, expect, it, vi } from 'vitest'
import { calculate, ApiError, NetworkError } from './calculator'

describe('calculate', () => {
  afterEach(() => {
    vi.restoreAllMocks()
  })

  it('returns the result on a successful response', async () => {
    vi.stubGlobal(
      'fetch',
      vi.fn().mockResolvedValue({
        ok: true,
        json: async () => ({ result: 15 }),
      }),
    )

    const response = await calculate({ operation: 'add', a: 10, b: 5 })
    expect(response.result).toBe(15)
  })

  it('throws ApiError with the backend message on a 400 response', async () => {
    vi.stubGlobal(
      'fetch',
      vi.fn().mockResolvedValue({
        ok: false,
        json: async () => ({ error: 'Division by zero' }),
      }),
    )

    await expect(calculate({ operation: 'divide', a: 5, b: 0 })).rejects.toThrow(ApiError)
    await expect(calculate({ operation: 'divide', a: 5, b: 0 })).rejects.toThrow('Division by zero')
  })

  it('throws NetworkError when fetch itself fails', async () => {
    vi.stubGlobal(
      'fetch',
      vi.fn().mockRejectedValue(new TypeError('Failed to fetch')),
    )

    await expect(calculate({ operation: 'add', a: 1, b: 2 })).rejects.toThrow(NetworkError)
  })

  it('throws ApiError when the response body is not valid JSON', async () => {
    vi.stubGlobal(
      'fetch',
      vi.fn().mockResolvedValue({
        ok: true,
        json: async () => {
          throw new Error('invalid json')
        },
      }),
    )

    await expect(calculate({ operation: 'add', a: 1, b: 2 })).rejects.toThrow(ApiError)
  })
})
