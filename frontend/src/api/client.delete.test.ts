// T-005: APIクライアント(削除。204はボディを読まない)
import { afterEach, describe, expect, it, vi } from 'vitest'
import { deleteTask, ApiError } from './client'

describe('api/client deleteTask (T-005)', () => {
  afterEach(() => vi.restoreAllMocks())

  it('deleteTask は DELETE を送り、204で正常終了する', async () => {
    vi.stubGlobal('fetch', vi.fn().mockResolvedValue(new Response(null, { status: 204 })))
    await expect(deleteTask('a1')).resolves.toBeUndefined()
    expect(fetch).toHaveBeenCalledWith('/api/tasks/a1', { method: 'DELETE' })
  })

  it('404はApiError(not_found)になる', async () => {
    vi.stubGlobal(
      'fetch',
      vi.fn().mockResolvedValue(
        new Response(JSON.stringify({ error: { code: 'not_found', message: 'ng' } }), {
          status: 404,
        }),
      ),
    )
    const err = await deleteTask('nope').catch((e: unknown) => e)
    expect(err).toBeInstanceOf(ApiError)
    expect((err as ApiError).code).toBe('not_found')
  })
})
