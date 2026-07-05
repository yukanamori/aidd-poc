// T-003: APIクライアント(状態遷移)
import { afterEach, describe, expect, it, vi } from 'vitest'
import { moveTask, ApiError } from './client'

describe('api/client moveTask (T-003)', () => {
  afterEach(() => vi.restoreAllMocks())

  it('moveTask は /api/tasks/{id}/move へ to をJSONで送信する', async () => {
    const moved = {
      id: 'a1',
      title: 'x',
      status: 'doing',
      createdAt: '2026-07-05T00:00:00Z',
      updatedAt: '2026-07-05T00:00:00Z',
    }
    vi.stubGlobal(
      'fetch',
      vi.fn().mockResolvedValue(new Response(JSON.stringify(moved), { status: 200 })),
    )
    await expect(moveTask('a1', 'doing')).resolves.toEqual(moved)
    expect(fetch).toHaveBeenCalledWith('/api/tasks/a1/move', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ to: 'doing' }),
    })
  })

  it('422はApiError(invalid_transition)になる', async () => {
    vi.stubGlobal(
      'fetch',
      vi.fn().mockResolvedValue(
        new Response(JSON.stringify({ error: { code: 'invalid_transition', message: 'ng' } }), {
          status: 422,
        }),
      ),
    )
    const err = await moveTask('a1', 'done').catch((e: unknown) => e)
    expect(err).toBeInstanceOf(ApiError)
    expect((err as ApiError).code).toBe('invalid_transition')
    expect((err as ApiError).status).toBe(422)
  })
})
