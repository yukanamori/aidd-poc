// T-002: App(Errorインスタンス以外の失敗値でもメッセージ表示できることの補足テスト)
import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
import App from './App'
import * as api from './api/client'

vi.mock('./api/client', async (importOriginal) => {
  const mod = await importOriginal<typeof import('./api/client')>()
  return {
    ...mod,
    listTasks: vi.fn(),
    createTask: vi.fn(),
  }
})

describe('App 補足 (T-002)', () => {
  it('一覧取得がErrorでない値で失敗してもメッセージを表示する', async () => {
    vi.mocked(api.listTasks).mockRejectedValue('boom-string')
    render(<App />)
    expect(await screen.findByRole('alert')).toHaveTextContent('boom-string')
  })

  it('作成がErrorでない値で失敗してもメッセージを表示する', async () => {
    const user = userEvent.setup()
    vi.mocked(api.listTasks).mockResolvedValue([])
    vi.mocked(api.createTask).mockRejectedValue('create-boom-string')

    render(<App />)
    await user.type(await screen.findByRole('textbox', { name: 'タスクのタイトル' }), 'x')
    await user.click(screen.getByRole('button', { name: '追加' }))

    expect(await screen.findByRole('alert')).toHaveTextContent('create-boom-string')
  })
})
