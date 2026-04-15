import { useState } from 'react'
import { useParams, useNavigate } from 'react-router'
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query'
import { Plus, ArrowLeft } from 'lucide-react'
import { Button } from '@/components/ui/button'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'
import { projectApi, taskApi, userApi } from '@/api'
import { TaskBoard } from '@/components/task-board'
import { TaskDialog } from '@/components/task-dialog'
import { toast } from 'sonner'
import type { Task, TaskStatus } from '@/types'

export function ProjectDetailPage() {
  const { id } = useParams<{ id: string }>()
  const navigate = useNavigate()
  const queryClient = useQueryClient()
  const [statusFilter, setStatusFilter] = useState<string>('all')
  const [priorityFilter, setPriorityFilter] = useState<string>('all')
  const [assigneeFilter, setAssigneeFilter] = useState<string>('all')
  const [dialogOpen, setDialogOpen] = useState(false)
  const [editingTask, setEditingTask] = useState<Task | null>(null)

  const { data: project, isLoading, error } = useQuery({
    queryKey: ['project', id],
    queryFn: () => projectApi.get(id!).then((r) => r.data),
    enabled: !!id,
  })

  const { data: usersData } = useQuery({
    queryKey: ['users'],
    queryFn: () => userApi.list().then((r) => r.data),
  })

  const usersMap: Record<string, string> = {}
  if (usersData?.users) {
    for (const u of usersData.users) {
      usersMap[u.id] = u.name
    }
  }

  const createTaskMutation = useMutation({
    mutationFn: (data: { title: string; description?: string; priority: string; assignee_id?: string; due_date?: string }) =>
      taskApi.create(id!, data),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['project', id] })
      setDialogOpen(false)
      toast.success('Task created')
    },
    onError: () => toast.error('Failed to create task'),
  })

  const updateTaskMutation = useMutation({
    mutationFn: ({ taskId, data }: { taskId: string; data: Partial<Task> }) =>
      taskApi.update(taskId, data),
    onMutate: async ({ taskId, data }) => {
      await queryClient.cancelQueries({ queryKey: ['project', id] })
      const previous = queryClient.getQueryData(['project', id])
      queryClient.setQueryData(['project', id], (old: typeof project) => {
        if (!old) return old
        return {
          ...old,
          tasks: old.tasks.map((t: Task) => (t.id === taskId ? { ...t, ...data } : t)),
        }
      })
      return { previous }
    },
    onError: (_err, _vars, context) => {
      if (context?.previous) {
        queryClient.setQueryData(['project', id], context.previous)
      }
      toast.error('Failed to update task')
    },
    onSettled: () => {
      queryClient.invalidateQueries({ queryKey: ['project', id] })
    },
    onSuccess: () => {
      setDialogOpen(false)
      setEditingTask(null)
    },
  })

  const deleteTaskMutation = useMutation({
    mutationFn: (taskId: string) => taskApi.delete(taskId),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['project', id] })
      setDialogOpen(false)
      setEditingTask(null)
      toast.success('Task deleted')
    },
    onError: () => toast.error('Failed to delete task'),
  })

  const handleStatusChange = (taskId: string, newStatus: TaskStatus) => {
    updateTaskMutation.mutate({ taskId, data: { status: newStatus } })
  }

  const handleTaskSubmit = (data: { title: string; description?: string; status: string; priority: string; assignee_id?: string; due_date?: string }) => {
    if (editingTask) {
      updateTaskMutation.mutate({ taskId: editingTask.id, data: data as Partial<Task> })
    } else {
      createTaskMutation.mutate(data)
    }
  }

  const handleTaskClick = (task: Task) => {
    setEditingTask(task)
    setDialogOpen(true)
  }

  if (isLoading) {
    return (
      <div className="flex items-center justify-center py-20">
        <div className="h-8 w-8 animate-spin rounded-full border-4 border-primary border-t-transparent" />
      </div>
    )
  }

  if (error || !project) {
    return (
      <div className="flex flex-col items-center justify-center py-20 text-destructive">
        <p>Failed to load project</p>
        <Button variant="outline" className="mt-4" onClick={() => navigate('/')}>
          Back to Projects
        </Button>
      </div>
    )
  }

  const filteredTasks = project.tasks.filter((t) => {
    if (statusFilter !== 'all' && t.status !== statusFilter) return false
    if (priorityFilter !== 'all' && t.priority !== priorityFilter) return false
    if (assigneeFilter !== 'all') {
      if (assigneeFilter === '__unassigned__') {
        if (t.assignee_id) return false
      } else if (t.assignee_id !== assigneeFilter) {
        return false
      }
    }
    return true
  })

  return (
    <div>
      <div className="mb-6">
        <Button variant="ghost" size="sm" onClick={() => navigate('/')} className="mb-3 -ml-2 text-muted-foreground hover:text-foreground">
          <ArrowLeft className="mr-1 h-4 w-4" />
          All Projects
        </Button>
        <div className="flex flex-col gap-4 sm:flex-row sm:items-end sm:justify-between">
          <div>
            <h1 className="text-2xl font-bold tracking-tight">{project.name}</h1>
            {project.description && (
              <p className="mt-1 text-sm text-muted-foreground">{project.description}</p>
            )}
            <p className="mt-1 text-xs text-muted-foreground">
              {project.tasks.length} task{project.tasks.length !== 1 ? 's' : ''}
            </p>
          </div>
          <div className="flex flex-wrap items-center gap-2">
            <Select value={statusFilter} onValueChange={(v) => { if (v) setStatusFilter(v) }}>
              <SelectTrigger className="w-[130px]">
                <SelectValue placeholder="Status" />
              </SelectTrigger>
              <SelectContent>
                <SelectItem value="all">All Status</SelectItem>
                <SelectItem value="todo">To Do</SelectItem>
                <SelectItem value="in_progress">In Progress</SelectItem>
                <SelectItem value="done">Done</SelectItem>
              </SelectContent>
            </Select>
            <Select value={priorityFilter} onValueChange={(v) => { if (v) setPriorityFilter(v) }}>
              <SelectTrigger className="w-[130px]">
                <SelectValue placeholder="Priority" />
              </SelectTrigger>
              <SelectContent>
                <SelectItem value="all">All Priority</SelectItem>
                <SelectItem value="low">Low</SelectItem>
                <SelectItem value="medium">Medium</SelectItem>
                <SelectItem value="high">High</SelectItem>
              </SelectContent>
            </Select>
            <Select value={assigneeFilter} onValueChange={(v) => { if (v) setAssigneeFilter(v) }}>
              <SelectTrigger className="w-[140px]">
                <SelectValue placeholder="Assignee" />
              </SelectTrigger>
              <SelectContent>
                <SelectItem value="all">All Assignees</SelectItem>
                <SelectItem value="__unassigned__">Unassigned</SelectItem>
                {usersData?.users?.map((u) => (
                  <SelectItem key={u.id} value={u.id}>{u.name}</SelectItem>
                ))}
              </SelectContent>
            </Select>
            <Button onClick={() => { setEditingTask(null); setDialogOpen(true) }}>
              <Plus className="mr-2 h-4 w-4" />
              Add Task
            </Button>
          </div>
        </div>
      </div>

      {project.tasks.length === 0 ? (
        <div className="flex flex-col items-center justify-center rounded-lg border border-dashed py-20 text-muted-foreground">
          <p className="text-lg font-medium">No tasks yet</p>
          <p className="text-sm">Create your first task to get started</p>
        </div>
      ) : (
        <TaskBoard
          tasks={filteredTasks}
          onTaskClick={handleTaskClick}
          onStatusChange={handleStatusChange}
          usersMap={usersMap}
        />
      )}

      <TaskDialog
        open={dialogOpen}
        onClose={() => { setDialogOpen(false); setEditingTask(null) }}
        onSubmit={handleTaskSubmit}
        onDelete={editingTask ? () => deleteTaskMutation.mutate(editingTask.id) : undefined}
        task={editingTask}
        isPending={createTaskMutation.isPending || updateTaskMutation.isPending}
        isDeleting={deleteTaskMutation.isPending}
        usersMap={usersMap}
      />
    </div>
  )
}
