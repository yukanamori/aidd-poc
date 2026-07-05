// T-002: App統合(作成の成功でボード更新、APIエラーでメッセージ表示)
import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi, beforeEach } from 'vitest'
import App from './App'
import * as api from './api/client'
import { ApiError } from './api/client'
import type { Task } from './api/types'

vi.mock('./api/client', async (importOriginal) => {
  const mod = await importOriginal<typeof import('./api/client')>()
  return {
    ...mod,
    listTasks: vi.fn(),
    createTask: vi.fn(),
  }
})

const task = (over: Partial<Task>): Task => ({
  id: '1',
  title: 't',
  status: 'todo',
  createdAt: '2026-07-05T00:00:00Z',
  updatedAt: '2026-07-05T00:00:00Z',
  ...over,
})

describe('App作成フロー (T-002)', () => {
  beforeEach(() => {
    vi.mocked(api.listTasks).mockResolvedValue([])
  })

  it('作成に成功するとTodo列にカードが表示される', async () => {
    const user = userEvent.setup()
    const created = task({ id: 'a1', title: '牛乳を買う' })
    vi.mocked(api.createTask).mockResolvedValue(created)
    vi.mocked(api.listTasks)
      .mockResolvedValueOnce([])
      .mockResolvedValue([created])

    render(<App />)
    await user.type(await screen.findByRole('textbox', { name: 'タスクのタイトル' }), '牛乳を買う')
    await user.click(screen.getByRole('button', { name: '追加' }))

    const todo = await screen.findByRole('region', { name: 'Todo' })
    expect(await screen.findByText('牛乳を買う')).toBeInTheDocument()
    expect(todo).toContainElement(screen.getByText('牛乳を買う'))
    expect(api.createTask).toHaveBeenCalledWith('牛乳を買う')
  })

  it('APIが400を返すとエラーメッセージを表示する', async () => {
    const user = userEvent.setup()
    vi.mocked(api.createTask).mockRejectedValue(
      new ApiError(400, 'invalid_title', 'タイトルが不正です'),
    )

    render(<App />)
    await user.type(await screen.findByRole('textbox', { name: 'タスクのタイトル' }), '  ')
    await user.click(screen.getByRole('button', { name: '追加' }))

    expect(await screen.findByRole('alert')).toHaveTextContent('タイトルが不正です')
  })
})
