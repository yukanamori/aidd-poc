// API契約(backend/internal/adapter/httpapi のDTOと1:1)
export type Status = 'todo' | 'doing' | 'done'

export interface Task {
  id: string
  title: string
  status: Status
  createdAt: string
  updatedAt: string
}

export interface ApiErrorBody {
  error: {
    code: string
    message: string
  }
}
