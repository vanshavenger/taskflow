export type User = {
  id: string
  name: string
  email: string
  created_at: string
}

export type Project = {
  id: string
  name: string
  description: string | null
  owner_id: string
  created_at: string
}

export type TaskStatus = 'todo' | 'in_progress' | 'done'
export type TaskPriority = 'low' | 'medium' | 'high'

export type Task = {
  id: string
  title: string
  description: string | null
  status: TaskStatus
  priority: TaskPriority
  project_id: string
  assignee_id: string | null
  creator_id: string
  due_date: string | null
  created_at: string
  updated_at: string
}

export type ProjectWithTasks = Project & {
  tasks: Task[]
}

export type AuthResponse = {
  token: string
  user: User
}

export type PaginatedResponse<T> = {
  total: number
  page: number
  limit: number
} & T

export type ProjectListResponse = PaginatedResponse<{ projects: Project[] }>
export type TaskListResponse = PaginatedResponse<{ tasks: Task[] }>

export type TaskStats = {
  by_status: Record<string, number>
  by_assignee: Record<string, Record<string, number>>
}

export type ApiError = {
  error: string
  fields?: Record<string, string>
}
