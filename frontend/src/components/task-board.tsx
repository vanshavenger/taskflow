import { DndContext, DragOverlay, closestCorners, useDroppable, type DragEndEvent, type DragStartEvent } from '@dnd-kit/core'
import { SortableContext, verticalListSortingStrategy } from '@dnd-kit/sortable'
import { useSortable } from '@dnd-kit/sortable'
import { CSS } from '@dnd-kit/utilities'
import { useState } from 'react'
import { GripVertical } from 'lucide-react'
import { TaskCard } from '@/components/task-card'
import type { Task, TaskStatus } from '@/types'

const columns: { id: TaskStatus; label: string; color: string }[] = [
  { id: 'todo', label: 'To Do', color: 'bg-slate-500' },
  { id: 'in_progress', label: 'In Progress', color: 'bg-blue-500' },
  { id: 'done', label: 'Done', color: 'bg-green-500' },
]

type TaskBoardProps = {
  tasks: Task[]
  onTaskClick: (task: Task) => void
  onStatusChange: (taskId: string, newStatus: TaskStatus) => void
  usersMap?: Record<string, string>
}

function SortableTask({ task, onClick, assigneeName }: { task: Task; onClick: () => void; assigneeName?: string }) {
  const { attributes, listeners, setNodeRef, transform, transition, isDragging } = useSortable({
    id: task.id,
    data: { status: task.status },
  })

  const style = {
    transform: CSS.Transform.toString(transform),
    transition,
    opacity: isDragging ? 0.5 : 1,
  }

  return (
    <div ref={setNodeRef} style={style} className="group relative">
      <div
        {...attributes}
        {...listeners}
        className="absolute left-0 top-0 z-10 flex h-full w-7 cursor-grab items-center justify-center rounded-l-lg opacity-0 transition-opacity group-hover:opacity-100 active:cursor-grabbing"
        aria-label="Drag to reorder"
      >
        <GripVertical className="h-3.5 w-3.5 text-muted-foreground" />
      </div>
      <TaskCard task={task} onClick={onClick} assigneeName={assigneeName} />
    </div>
  )
}

function DroppableColumn({ id, children }: { id: string; children: React.ReactNode }) {
  const { setNodeRef, isOver } = useDroppable({ id })

  return (
    <div
      ref={setNodeRef}
      className={`space-y-2 min-h-[120px] rounded-md p-1 transition-colors ${isOver ? 'bg-primary/10 ring-2 ring-primary/30' : ''}`}
    >
      {children}
    </div>
  )
}

export function TaskBoard({ tasks, onTaskClick, onStatusChange, usersMap = {} }: TaskBoardProps) {
  const [activeTask, setActiveTask] = useState<Task | null>(null)

  const handleDragStart = (event: DragStartEvent) => {
    const task = tasks.find((t) => t.id === event.active.id)
    if (task) setActiveTask(task)
  }

  const handleDragEnd = (event: DragEndEvent) => {
    setActiveTask(null)
    const { active, over } = event
    if (!over) return

    const activeId = active.id as string
    const overId = over.id as string

    const activeTaskData = tasks.find((t) => t.id === activeId)
    if (!activeTaskData) return

    let targetStatus: TaskStatus | undefined

    if (['todo', 'in_progress', 'done'].includes(overId)) {
      targetStatus = overId as TaskStatus
    } else {
      const overTask = tasks.find((t) => t.id === overId)
      if (overTask) targetStatus = overTask.status
    }

    if (targetStatus && targetStatus !== activeTaskData.status) {
      onStatusChange(activeId, targetStatus)
    }
  }

  return (
    <DndContext collisionDetection={closestCorners} onDragStart={handleDragStart} onDragEnd={handleDragEnd}>
      <div className="flex gap-4 overflow-x-auto pb-4 md:grid md:grid-cols-3 md:overflow-x-visible md:pb-0">
        {columns.map((col) => {
          const colTasks = tasks.filter((t) => t.status === col.id)
          return (
            <div key={col.id} className="min-w-[280px] shrink-0 rounded-lg border bg-muted/30 p-3 md:min-w-0 md:shrink">
              <div className="mb-3 flex items-center gap-2">
                <div className={`h-2.5 w-2.5 rounded-full ${col.color}`} />
                <h3 className="font-semibold text-sm">{col.label}</h3>
                <span className="ml-auto rounded-full bg-muted px-2 py-0.5 text-xs font-medium">
                  {colTasks.length}
                </span>
              </div>
              <SortableContext
                id={col.id}
                items={colTasks.map((t) => t.id)}
                strategy={verticalListSortingStrategy}
              >
                <DroppableColumn id={col.id}>
                  {colTasks.length === 0 ? (
                    <div className="flex items-center justify-center rounded-md border border-dashed py-8 text-xs text-muted-foreground">
                      Drop tasks here
                    </div>
                  ) : (
                    colTasks.map((task) => (
                      <SortableTask key={task.id} task={task} onClick={() => onTaskClick(task)} assigneeName={task.assignee_id ? usersMap[task.assignee_id] : undefined} />
                    ))
                  )}
                </DroppableColumn>
              </SortableContext>
            </div>
          )
        })}
      </div>

      <DragOverlay>
        {activeTask ? <TaskCard task={activeTask} onClick={() => {}} assigneeName={activeTask.assignee_id ? usersMap[activeTask.assignee_id] : undefined} /> : null}
      </DragOverlay>
    </DndContext>
  )
}
