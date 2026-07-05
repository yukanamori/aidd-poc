// T-001: APIクライアント(一覧取得)
import { afterEach, describe, expect, it, vi } from 'vitest'
import { listTasks, ApiError } from './client'

describe('api/client (T-001)', () => {
  afterEach(() => vi.restoreAllMocks())

  it('listTasks はタスク配列を返す', async () => {
    const tasks = [
      {
        id: '1',
        title: 't',
        status: 'todo',
        createdAt: '2026-07-05T00:00:00Z',
        updatedAt: '2026-07-05T00:00:00Z',
      },
    ]
    vi.stubGlobal(
      'fetch',
      vi.fn().mockResolvedValue(new Response(JSON.stringify({ tasks }), { status: 200 })),
    )
    await expect(listTasks()).resolves.toEqual(tasks)
    expect(fetch).toHaveBeenCalledWith('/api/tasks', undefined)
  })

  it('エラーレスポンスは ApiError(code/message) になる', async () => {
    vi.stubGlobal(
      'fetch',
      vi.fn().mockResolvedValue(
        new Response(JSON.stringify({ error: { code: 'internal', message: 'ng' } }), {
          status: 500,
        }),
      ),
    )
    const err = await listTasks().catch((e) => e)
    expect(err).toBeInstanceOf(ApiError)
    expect((err as ApiError).code).toBe('internal')
    expect((err as ApiError).message).toBe('ng')
  })
})
