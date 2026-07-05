import type { Status, Task } from './api/types'

const COLUMNS: { status: Status; label: string }[] = [
  { status: 'todo', label: 'Todo' },
  { status: 'doing', label: 'Doing' },
  { status: 'done', label: 'Done' },
]

interface BoardProps {
  tasks: Task[]
}

export default function Board({ tasks }: BoardProps) {
  return (
    <div className="board">
      {COLUMNS.map(({ status, label }) => (
        <section key={status} className="column" aria-label={label}>
          <h2>{label}</h2>
          <ul>
            {tasks
              .filter((t) => t.status === status)
              .map((t) => (
                <li key={t.id} className="card">
                  {t.title}
                </li>
              ))}
          </ul>
        </section>
      ))}
    </div>
  )
}
