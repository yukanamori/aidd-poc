// T-002: タスク作成フォーム
import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
import TaskForm from './TaskForm'

describe('TaskForm (T-002)', () => {
  it('入力が空のとき追加ボタンは無効', () => {
    render(<TaskForm onCreate={vi.fn()} />)
    expect(screen.getByRole('button', { name: '追加' })).toBeDisabled()
  })

  it('入力するとボタンが有効になり、送信でonCreateが呼ばれ入力欄が空に戻る', async () => {
    const user = userEvent.setup()
    const onCreate = vi.fn().mockResolvedValue(undefined)
    render(<TaskForm onCreate={onCreate} />)

    const input = screen.getByRole('textbox', { name: 'タスクのタイトル' })
    await user.type(input, '牛乳を買う')
    const button = screen.getByRole('button', { name: '追加' })
    expect(button).toBeEnabled()

    await user.click(button)
    expect(onCreate).toHaveBeenCalledWith('牛乳を買う')
    expect(input).toHaveValue('')
  })

  it('onCreateが失敗したら入力値は保持される(再送信できる)', async () => {
    const user = userEvent.setup()
    const onCreate = vi.fn().mockRejectedValue(new Error('ng'))
    render(<TaskForm onCreate={onCreate} />)

    const input = screen.getByRole('textbox', { name: 'タスクのタイトル' })
    await user.type(input, 'x')
    await user.click(screen.getByRole('button', { name: '追加' }))
    expect(input).toHaveValue('x')
  })
})
