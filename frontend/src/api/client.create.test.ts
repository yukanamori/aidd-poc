// T-002: APIクライアント(タスク作成)
import { afterEach, describe, expect, it, vi } from 'vitest'
import { createTask, listTasks, ApiError } from './client'

describe('api/client createTask (T-002)', () => {
  afterEach(() => vi.restoreAllMocks())

  it('createTask はタイトルをJSONで送信し、作成されたタスクを返す', async () => {
    const created = {
      id: 'a1',
      title: '牛乳を買う',
      status: 'todo',
      createdAt: '2026-07-05T00:00:00Z',
      updatedAt: '2026-07-05T00:00:00Z',
    }
    vi.stubGlobal(
      'fetch',
      vi.fn().mockResolvedValue(new Response(JSON.stringify(created), { status: 201 })),
    )
    await expect(createTask('牛乳を買う')).resolves.toEqual(created)
    expect(fetch).toHaveBeenCalledWith('/api/tasks', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ title: '牛乳を買う' }),
    })
  })

  it('エラーボディがJSONとして解釈できない場合はcode=unknown/HTTPステータス文言になる', async () => {
    vi.stubGlobal('fetch', vi.fn().mockResolvedValue(new Response('not json', { status: 500 })))
    const err = await listTasks().catch((e) => e)
    expect(err).toBeInstanceOf(ApiError)
    expect((err as ApiError).code).toBe('unknown')
    expect((err as ApiError).message).toBe('HTTP 500')
  })
})
