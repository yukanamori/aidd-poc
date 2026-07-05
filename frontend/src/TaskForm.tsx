// T-002: タスク作成フォーム
import { useState } from 'react'
import type { FormEvent } from 'react'

interface TaskFormProps {
  onCreate: (title: string) => Promise<void>
}

export default function TaskForm({ onCreate }: TaskFormProps) {
  const [title, setTitle] = useState('')

  const handleSubmit = (e: FormEvent<HTMLFormElement>) => {
    e.preventDefault()
    void onCreate(title)
      .then(() => {
        setTitle('')
      })
      .catch(() => {
        // 失敗時は入力値を保持する(再送信できるようにする)。
        // エラー表示はonCreate呼び出し側(App)の責務。
      })
  }

  return (
    <form onSubmit={handleSubmit}>
      <input
        aria-label="タスクのタイトル"
        value={title}
        onChange={(e) => setTitle(e.target.value)}
      />
      <button type="submit" disabled={title === ''}>
        追加
      </button>
    </form>
  )
}
