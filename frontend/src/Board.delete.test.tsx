// T-005: カードの削除ボタン(全列に表示)
import { render, screen, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
import Board from './Board'
import type { Task } from './api/types'

const task = (id: string, status: Task['status']): Task => ({
  id,
  title: `task-${id}`,
  status,
  createdAt: '2026-07-05T00:00:00Z',
  updatedAt: '2026-07-05T00:00:00Z',
})

describe('Board削除ボタン (T-005)', () => {
  const tasks = [task('t1', 'todo'), task('d1', 'doing'), task('n1', 'done')]

  it('すべての列のカードに「×」がある', () => {
    render(<Board tasks={tasks} onMove={vi.fn()} onDelete={vi.fn()} />)
    for (const col of ['Todo', 'Doing', 'Done']) {
      const card = within(screen.getByRole('region', { name: col })).getByRole('listitem')
      expect(within(card).getByRole('button', { name: '×' })).toBeInTheDocument()
    }
  })

  it('「×」でonDeleteがタスクIDとともに呼ばれる', async () => {
    const user = userEvent.setup()
    const onDelete = vi.fn()
    render(<Board tasks={tasks} onMove={vi.fn()} onDelete={onDelete} />)
    const card = within(screen.getByRole('region', { name: 'Doing' })).getByRole('listitem')
    await user.click(within(card).getByRole('button', { name: '×' }))
    expect(onDelete).toHaveBeenCalledWith('d1')
  })
})
