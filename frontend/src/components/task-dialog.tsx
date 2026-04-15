import { useEffect, useState } from 'react'
import { useForm } from 'react-hook-form'
import { z } from 'zod'
import { zodResolver } from '@hookform/resolvers/zod'
import { useQuery } from '@tanstack/react-query'
import { Sheet, SheetContent, SheetHeader, SheetTitle, SheetDescription } from '@/components/ui/sheet'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'
import { Separator } from '@/components/ui/separator'
import { ConfirmDialog } from '@/components/confirm-dialog'
import { Trash2, ArrowUpRight, Minus, ArrowDownRight, CheckCircle2, Timer, ListTodo, User } from 'lucide-react'
import { userApi } from '@/api'
import type { Task } from '@/types'

const taskSchema = z.object({
  title: z.string().min(1, 'Title is required'),
  description: z.string().optional(),
  status: z.enum(['todo', 'in_progress', 'done']),
  priority: z.enum(['low', 'medium', 'high']),
  assignee_id: z.string().optional(),
  due_date: z.string().optional(),
})

type TaskFormData = z.infer<typeof taskSchema>

type TaskDialogProps = {
  open: boolean
  onClose: () => void
  onSubmit: (data: TaskFormData) => void
  onDelete?: () => void
  task?: Task | null
  isPending?: boolean
  isDeleting?: boolean
  usersMap?: Record<string, string>
}

export function TaskDialog({ open, onClose, onSubmit, onDelete, task, isPending, isDeleting, usersMap = {} }: TaskDialogProps) {
  const [confirmOpen, setConfirmOpen] = useState(false)
  const {
    register,
    handleSubmit,
    setValue,
    reset,
    watch,
    formState: { errors },
  } = useForm<TaskFormData>({
    resolver: zodResolver(taskSchema),
    defaultValues: {
      title: '',
      description: '',
      status: 'todo',
      priority: 'medium',
      assignee_id: '',
      due_date: '',
    },
  })

  const { data: usersData } = useQuery({
    queryKey: ['users'],
    queryFn: () => userApi.list().then((r) => r.data),
    enabled: open,
  })

  useEffect(() => {
    if (task) {
      reset({
        title: task.title,
        description: task.description || '',
        status: task.status,
        priority: task.priority,
        assignee_id: task.assignee_id || '',
        due_date: task.due_date ? task.due_date.split('T')[0] : '',
      })
    } else {
      reset({
        title: '',
        description: '',
        status: 'todo',
        priority: 'medium',
        assignee_id: '',
        due_date: '',
      })
    }
  }, [task, reset])

  const handleFormSubmit = (data: TaskFormData) => {
    onSubmit({
      ...data,
      description: data.description || undefined,
      assignee_id: data.assignee_id || undefined,
      due_date: data.due_date || undefined,
    })
  }

  const users = usersData?.users ?? []

  return (
    <Sheet open={open} onOpenChange={(v) => !v && onClose()}>
      <SheetContent side="right" className="overflow-y-auto">
        <SheetHeader>
          <SheetTitle>{task ? 'Edit Task' : 'New Task'}</SheetTitle>
          <SheetDescription>
            {task ? 'Update the task details below.' : 'Fill in the details to create a new task.'}
          </SheetDescription>
        </SheetHeader>

        <form onSubmit={handleSubmit(handleFormSubmit)} className="flex flex-1 flex-col gap-6 px-4 pb-6">
          <div className="space-y-5">
            <div className="space-y-2">
              <Label htmlFor="task-title">Title</Label>
              <Input id="task-title" {...register('title')} placeholder="e.g. Design homepage layout" className="h-10" />
              {errors.title && <p className="text-sm text-destructive">{errors.title.message}</p>}
            </div>

            <div className="space-y-2">
              <Label htmlFor="task-desc">Description</Label>
              <textarea
                id="task-desc"
                {...register('description')}
                placeholder="What needs to be done..."
                className="flex min-h-[100px] w-full rounded-md border border-input bg-transparent px-3 py-2.5 text-sm leading-relaxed shadow-xs placeholder:text-muted-foreground focus-visible:outline-none focus-visible:ring-1 focus-visible:ring-ring"
                rows={4}
              />
            </div>
          </div>

          <Separator />

          <div className="space-y-5">
            <p className="text-xs font-medium uppercase tracking-wider text-muted-foreground">Details</p>

            <div className="space-y-4">
              <div className="space-y-2">
                <Label>Status</Label>
                <Select value={watch('status')} onValueChange={(v) => setValue('status', v as TaskFormData['status'])}>
                  <SelectTrigger className="h-10 w-full">
                    <SelectValue>
                      <span className="flex items-center gap-2">
                        {watch('status') === 'todo' && <><ListTodo className="h-3.5 w-3.5 text-muted-foreground" /> To Do</>}
                        {watch('status') === 'in_progress' && <><Timer className="h-3.5 w-3.5 text-blue-500" /> In Progress</>}
                        {watch('status') === 'done' && <><CheckCircle2 className="h-3.5 w-3.5 text-emerald-500" /> Done</>}
                      </span>
                    </SelectValue>
                  </SelectTrigger>
                  <SelectContent>
                    <SelectItem value="todo">
                      <div className="flex items-center gap-2.5 py-0.5">
                        <ListTodo className="h-4 w-4 text-muted-foreground" />
                        <div className="flex flex-col">
                          <span className="text-sm">To Do</span>
                          <span className="text-xs text-muted-foreground">Not started yet</span>
                        </div>
                      </div>
                    </SelectItem>
                    <SelectItem value="in_progress">
                      <div className="flex items-center gap-2.5 py-0.5">
                        <Timer className="h-4 w-4 text-blue-500" />
                        <div className="flex flex-col">
                          <span className="text-sm">In Progress</span>
                          <span className="text-xs text-muted-foreground">Currently being worked on</span>
                        </div>
                      </div>
                    </SelectItem>
                    <SelectItem value="done">
                      <div className="flex items-center gap-2.5 py-0.5">
                        <CheckCircle2 className="h-4 w-4 text-emerald-500" />
                        <div className="flex flex-col">
                          <span className="text-sm">Done</span>
                          <span className="text-xs text-muted-foreground">Completed</span>
                        </div>
                      </div>
                    </SelectItem>
                  </SelectContent>
                </Select>
              </div>

              <div className="space-y-2">
                <Label>Priority</Label>
                <Select value={watch('priority')} onValueChange={(v) => setValue('priority', v as TaskFormData['priority'])}>
                  <SelectTrigger className="h-10 w-full">
                    <SelectValue>
                      <span className="flex items-center gap-2">
                        {watch('priority') === 'low' && <><ArrowDownRight className="h-3.5 w-3.5 text-emerald-500" /> Low</>}
                        {watch('priority') === 'medium' && <><Minus className="h-3.5 w-3.5 text-amber-500" /> Medium</>}
                        {watch('priority') === 'high' && <><ArrowUpRight className="h-3.5 w-3.5 text-red-500" /> High</>}
                      </span>
                    </SelectValue>
                  </SelectTrigger>
                  <SelectContent>
                    <SelectItem value="low">
                      <div className="flex items-center gap-2.5 py-0.5">
                        <ArrowDownRight className="h-4 w-4 text-emerald-500" />
                        <div className="flex flex-col">
                          <span className="text-sm">Low</span>
                          <span className="text-xs text-muted-foreground">Can wait, no rush</span>
                        </div>
                      </div>
                    </SelectItem>
                    <SelectItem value="medium">
                      <div className="flex items-center gap-2.5 py-0.5">
                        <Minus className="h-4 w-4 text-amber-500" />
                        <div className="flex flex-col">
                          <span className="text-sm">Medium</span>
                          <span className="text-xs text-muted-foreground">Normal priority</span>
                        </div>
                      </div>
                    </SelectItem>
                    <SelectItem value="high">
                      <div className="flex items-center gap-2.5 py-0.5">
                        <ArrowUpRight className="h-4 w-4 text-red-500" />
                        <div className="flex flex-col">
                          <span className="text-sm">High</span>
                          <span className="text-xs text-muted-foreground">Needs attention soon</span>
                        </div>
                      </div>
                    </SelectItem>
                  </SelectContent>
                </Select>
              </div>

              <div className="space-y-2">
                <Label>Assignee</Label>
                <Select
                  value={watch('assignee_id') || '__none__'}
                  onValueChange={(v) => setValue('assignee_id', v === '__none__' ? '' : (v ?? ''))}
                >
                  <SelectTrigger className="h-10 w-full">
                    <SelectValue>
                      <span className="flex items-center gap-2">
                        <User className="h-3.5 w-3.5 text-muted-foreground" />
                        {(() => {
                          const aid = watch('assignee_id')
                          if (!aid) return 'Unassigned'
                          const user = users.find((u) => u.id === aid)
                          return user?.name ?? usersMap[aid] ?? 'Unassigned'
                        })()}
                      </span>
                    </SelectValue>
                  </SelectTrigger>
                  <SelectContent className="min-w-[280px]">
                    <SelectItem value="__none__">
                      <div className="flex items-center gap-2.5 py-0.5">
                        <div className="flex h-7 w-7 items-center justify-center rounded-full bg-muted">
                          <User className="h-3.5 w-3.5 text-muted-foreground" />
                        </div>
                        <span className="text-sm text-muted-foreground">Unassigned</span>
                      </div>
                    </SelectItem>
                    {users.map((u) => (
                      <SelectItem key={u.id} value={u.id}>
                        <div className="flex items-center gap-2.5 py-0.5">
                          <div className="flex h-7 w-7 shrink-0 items-center justify-center rounded-full bg-primary/10 text-xs font-medium text-primary">
                            {u.name.split(' ').map((n) => n[0]).join('').slice(0, 2).toUpperCase()}
                          </div>
                          <div className="flex flex-col">
                            <span className="text-sm">{u.name}</span>
                            <span className="text-xs text-muted-foreground">{u.email}</span>
                          </div>
                        </div>
                      </SelectItem>
                    ))}
                  </SelectContent>
                </Select>
              </div>

              <div className="space-y-2">
                <Label htmlFor="task-due">Due Date</Label>
                <Input id="task-due" type="date" {...register('due_date')} className="h-10 w-full" />
              </div>
            </div>
          </div>

          <div className="mt-auto space-y-3 pt-4">
            <Button type="submit" className="h-10 w-full" disabled={isPending}>
              {isPending ? 'Saving...' : task ? 'Update Task' : 'Create Task'}
            </Button>

            {task && onDelete && (
              <Button
                type="button"
                variant="ghost"
                className="h-10 w-full text-destructive hover:text-destructive hover:bg-destructive/10"
                disabled={isDeleting}
                onClick={() => setConfirmOpen(true)}
              >
                <Trash2 className="mr-2 h-4 w-4" />
                {isDeleting ? 'Deleting...' : 'Delete Task'}
              </Button>
            )}
          </div>
        </form>
      </SheetContent>

      <ConfirmDialog
        open={confirmOpen}
        onOpenChange={setConfirmOpen}
        title="Delete task?"
        description="Are you sure you want to delete this task? This action cannot be undone."
        confirmLabel="Delete"
        onConfirm={() => {
          setConfirmOpen(false)
          onDelete?.()
        }}
        isPending={isDeleting}
      />
    </Sheet>
  )
}
