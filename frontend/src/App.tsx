import { useCallback, useEffect, useState } from 'react'
import Board from './Board'
import TaskForm from './TaskForm'
import { createTask, deleteTask, listTasks, moveTask } from './api/client'
import type { Status, Task } from './api/types'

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

  const handleMove = useCallback(
    async (id: string, to: Status) => {
      try {
        await moveTask(id, to)
        setError(null)
        refresh()
      } catch (e) {
        setError(e instanceof Error ? e.message : String(e))
      }
    },
    [refresh],
  )

  const handleDelete = useCallback(
    async (id: string) => {
      try {
        await deleteTask(id)
        setError(null)
        refresh()
      } catch (e) {
        setError(e instanceof Error ? e.message : String(e))
      }
    },
    [refresh],
  )

  return (
    <main>
      <h1>Kanban</h1>
      {error && <p role="alert">{error}</p>}
      <TaskForm onCreate={handleCreate} />
      <Board tasks={tasks} onMove={handleMove} onDelete={handleDelete} />
    </main>
  )
}

export default App
