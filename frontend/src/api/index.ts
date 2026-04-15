import api from './client'
import type {
  AuthResponse,
  ProjectListResponse,
  ProjectWithTasks,
  Project,
  Task,
  TaskListResponse,
  TaskStats,
  User,
} from '@/types'

export const authApi = {
  register: (data: { name: string; email: string; password: string }) =>
    api.post<AuthResponse>('/auth/register', data),

  login: (data: { email: string; password: string }) =>
    api.post<AuthResponse>('/auth/login', data),
}

export const userApi = {
  list: () => api.get<{ users: Pick<User, 'id' | 'name' | 'email'>[] }>('/users'),
}

export const projectApi = {
  list: (page = 1, limit = 20) =>
    api.get<ProjectListResponse>('/projects', { params: { page, limit } }),

  get: (id: string) =>
    api.get<ProjectWithTasks>(`/projects/${id}`),

  create: (data: { name: string; description?: string }) =>
    api.post<Project>('/projects', data),

  update: (id: string, data: { name?: string; description?: string }) =>
    api.patch<Project>(`/projects/${id}`, data),

  delete: (id: string) =>
    api.delete(`/projects/${id}`),

  stats: (id: string) =>
    api.get<TaskStats>(`/projects/${id}/stats`),
}

export const taskApi = {
  list: (projectId: string, params?: { status?: string; assignee?: string; page?: number; limit?: number }) =>
    api.get<TaskListResponse>(`/projects/${projectId}/tasks`, { params }),

  create: (projectId: string, data: { title: string; description?: string; priority: string; assignee_id?: string; due_date?: string }) =>
    api.post<Task>(`/projects/${projectId}/tasks`, data),

  update: (id: string, data: Partial<Pick<Task, 'title' | 'description' | 'status' | 'priority' | 'assignee_id' | 'due_date'>>) =>
    api.patch<Task>(`/tasks/${id}`, data),

  delete: (id: string) =>
    api.delete(`/tasks/${id}`),
}
