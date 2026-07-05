import type { Status, Task } from './api/types'

const COLUMNS: { status: Status; label: string }[] = [
  { status: 'todo', label: 'Todo' },
  { status: 'doing', label: 'Doing' },
  { status: 'done', label: 'Done' },
]

interface BoardProps {
  tasks: Task[]
  onMove: (id: string, to: Status) => void
  onDelete?: (id: string) => void
}

export default function Board({ tasks, onMove, onDelete }: BoardProps) {
  return (
    <div className="board">
      {COLUMNS.map(({ status, label }, index) => (
        <section key={status} className="column" aria-label={label}>
          <h2>{label}</h2>
          <ul>
            {tasks
              .filter((t) => t.status === status)
              .map((t) => (
                <li key={t.id} className="card">
                  {t.title}
                  {index > 0 && (
                    <button type="button" onClick={() => onMove(t.id, COLUMNS[index - 1].status)}>
                      ←
                    </button>
                  )}
                  {index < COLUMNS.length - 1 && (
                    <button type="button" onClick={() => onMove(t.id, COLUMNS[index + 1].status)}>
                      →
                    </button>
                  )}
                  <button type="button" onClick={() => onDelete?.(t.id)}>
                    ×
                  </button>
                </li>
              ))}
          </ul>
        </section>
      ))}
    </div>
  )
}
