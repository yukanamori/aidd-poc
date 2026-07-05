import { useCallback, useEffect, useState } from 'react'
import Board from './Board'
import TaskForm from './TaskForm'
import { createTask, listTasks } from './api/client'
import type { Task } from './api/types'

function App() {
  const [tasks, setTasks] = useState<Task[]>([])
  const [error, setError] = useState<string | null>(null)

  const refresh = useCallback(() => {
    listTasks().then(
      (fetched) => {
        setTasks(fetched)
        setError(null)
      },
      (e: unknown) => {
        setError(e instanceof Error ? e.message : String(e))
      },
    )
  }, [])

  useEffect(() => {
    refresh()
  }, [refresh])

  const handleCreate = useCallback(
    async (title: string) => {
      try {
        await createTask(title)
        setError(null)
        refresh()
      } catch (e) {
        setError(e instanceof Error ? e.message : String(e))
        throw e
      }
    },
    [refresh],
  )

  return (
    <main>
      <h1>Kanban</h1>
      {error && <p role="alert">{error}</p>}
      <TaskForm onCreate={handleCreate} />
      <Board tasks={tasks} />
    </main>
  )
}

export default App
