// T-003: カードの遷移ボタン(隣接列のみ。端の列では非表示)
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

describe('Board遷移ボタン (T-003)', () => {
  const tasks = [task('t1', 'todo'), task('d1', 'doing'), task('n1', 'done')]

  it('Todo列のカードに「←」はなく「→」がある', () => {
    render(<Board tasks={tasks} onMove={vi.fn()} />)
    const card = within(screen.getByRole('region', { name: 'Todo' })).getByRole('listitem')
    expect(within(card).queryByRole('button', { name: '←' })).not.toBeInTheDocument()
    expect(within(card).getByRole('button', { name: '→' })).toBeInTheDocument()
  })

  it('Done列のカードに「→」はなく「←」がある', () => {
    render(<Board tasks={tasks} onMove={vi.fn()} />)
    const card = within(screen.getByRole('region', { name: 'Done' })).getByRole('listitem')
    expect(within(card).queryByRole('button', { name: '→' })).not.toBeInTheDocument()
    expect(within(card).getByRole('button', { name: '←' })).toBeInTheDocument()
  })

  it('Doing列のカードには両方向のボタンがある', () => {
    render(<Board tasks={tasks} onMove={vi.fn()} />)
    const card = within(screen.getByRole('region', { name: 'Doing' })).getByRole('listitem')
    expect(within(card).getByRole('button', { name: '←' })).toBeInTheDocument()
    expect(within(card).getByRole('button', { name: '→' })).toBeInTheDocument()
  })

  it('「→」で隣の列へのonMove、「←」で逆隣へのonMoveが呼ばれる', async () => {
    const user = userEvent.setup()
    const onMove = vi.fn()
    render(<Board tasks={tasks} onMove={onMove} />)

    const todoCard = within(screen.getByRole('region', { name: 'Todo' })).getByRole('listitem')
    await user.click(within(todoCard).getByRole('button', { name: '→' }))
    expect(onMove).toHaveBeenCalledWith('t1', 'doing')

    const doneCard = within(screen.getByRole('region', { name: 'Done' })).getByRole('listitem')
    await user.click(within(doneCard).getByRole('button', { name: '←' }))
    expect(onMove).toHaveBeenCalledWith('n1', 'doing')
  })
})
