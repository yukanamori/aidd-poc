// T-001: ボードに見出し「Kanban」と3列(Todo/Doing/Done)が表示される
import { render, screen } from '@testing-library/react'
import { describe, expect, it, vi, beforeEach } from 'vitest'
import App from './App'
import * as api from './api/client'

vi.mock('./api/client')

describe('App (T-001)', () => {
  beforeEach(() => {
    vi.mocked(api.listTasks).mockResolvedValue([])
  })

  it('見出しKanbanを表示する', async () => {
    render(<App />)
    expect(await screen.findByRole('heading', { name: 'Kanban' })).toBeInTheDocument()
  })

  it('Todo/Doing/Doneの3列を表示する', async () => {
    render(<App />)
    for (const name of ['Todo', 'Doing', 'Done']) {
      expect(await screen.findByRole('region', { name })).toBeInTheDocument()
    }
  })

  it('一覧取得に失敗したらエラーメッセージを表示する', async () => {
    vi.mocked(api.listTasks).mockRejectedValue(new Error('boom'))
    render(<App />)
    expect(await screen.findByRole('alert')).toHaveTextContent('boom')
  })
})
