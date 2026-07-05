// APIクライアント。fetch呼び出しはこのモジュールに集約する(CLAUDE.md)。
import type { ApiErrorBody, Status, Task } from './types'

export class ApiError extends Error {
  readonly code: string
  readonly status: number

  constructor(status: number, code: string, message: string) {
    super(message)
    this.name = 'ApiError'
    this.status = status
    this.code = code
  }
}

async function request<T>(path: string, init?: RequestInit): Promise<T> {
  const res = await fetch(path, init)
  if (!res.ok) {
    const body = (await res.json().catch(() => null)) as ApiErrorBody | null
    throw new ApiError(
      res.status,
      body?.error.code ?? 'unknown',
      body?.error.message ?? `HTTP ${res.status}`,
    )
  }
  return (await res.json()) as T
}

// requestNoContent は204(ボディなし)を期待するリクエスト用。json()を呼ばない。
async function requestNoContent(path: string, init?: RequestInit): Promise<void> {
  const res = await fetch(path, init)
  if (!res.ok) {
    const body = (await res.json().catch(() => null)) as ApiErrorBody | null
    throw new ApiError(
      res.status,
      body?.error.code ?? 'unknown',
      body?.error.message ?? `HTTP ${res.status}`,
    )
  }
}

export async function listTasks(): Promise<Task[]> {
  const body = await request<{ tasks: Task[] }>('/api/tasks')
  return body.tasks
}

export async function createTask(title: string): Promise<Task> {
  return request<Task>('/api/tasks', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ title }),
  })
}

export async function moveTask(id: string, to: Status): Promise<Task> {
  return request<Task>(`/api/tasks/${id}/move`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ to }),
  })
}

export async function deleteTask(id: string): Promise<void> {
  return requestNoContent(`/api/tasks/${id}`, { method: 'DELETE' })
}
