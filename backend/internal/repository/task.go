package repository

import (
	"context"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/vansh-chopra/taskflow/backend/internal/model"
)

type TaskRepository struct {
	pool *pgxpool.Pool
}

func NewTaskRepository(pool *pgxpool.Pool) *TaskRepository {
	return &TaskRepository{pool: pool}
}

func (r *TaskRepository) Create(ctx context.Context, task *model.Task) error {
	return r.pool.QueryRow(ctx,
		`INSERT INTO tasks (id, title, description, status, priority, project_id, assignee_id, creator_id, due_date)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
		 RETURNING created_at, updated_at`,
		task.ID, task.Title, task.Description, task.Status, task.Priority,
		task.ProjectID, task.AssigneeID, task.CreatorID, task.DueDate,
	).Scan(&task.CreatedAt, &task.UpdatedAt)
}

func (r *TaskRepository) GetByID(ctx context.Context, id uuid.UUID) (*model.Task, error) {
	task := &model.Task{}
	err := r.pool.QueryRow(ctx,
		`SELECT id, title, description, status, priority, project_id, assignee_id, creator_id, due_date, created_at, updated_at
		 FROM tasks WHERE id = $1`,
		id,
	).Scan(&task.ID, &task.Title, &task.Description, &task.Status, &task.Priority,
		&task.ProjectID, &task.AssigneeID, &task.CreatorID, &task.DueDate, &task.CreatedAt, &task.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return task, nil
}

func (r *TaskRepository) ListByProject(ctx context.Context, projectID uuid.UUID, status string, assigneeID string, page, limit int) ([]model.Task, int, error) {
	conditions := []string{"project_id = $1"}
	args := []interface{}{projectID}
	argIdx := 2

	if status != "" {
		conditions = append(conditions, fmt.Sprintf("status = $%d", argIdx))
		args = append(args, status)
		argIdx++
	}

	if assigneeID != "" {
		parsed, err := uuid.Parse(assigneeID)
		if err == nil {
			conditions = append(conditions, fmt.Sprintf("assignee_id = $%d", argIdx))
			args = append(args, parsed)
			argIdx++
		}
	}

	where := strings.Join(conditions, " AND ")

	var total int
	countQuery := fmt.Sprintf("SELECT COUNT(*) FROM tasks WHERE %s", where)
	err := r.pool.QueryRow(ctx, countQuery, args...).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * limit
	args = append(args, limit, offset)
	query := fmt.Sprintf(
		`SELECT id, title, description, status, priority, project_id, assignee_id, creator_id, due_date, created_at, updated_at
		 FROM tasks WHERE %s ORDER BY created_at DESC LIMIT $%d OFFSET $%d`,
		where, argIdx, argIdx+1,
	)

	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var tasks []model.Task
	for rows.Next() {
		var t model.Task
		if err := rows.Scan(&t.ID, &t.Title, &t.Description, &t.Status, &t.Priority,
			&t.ProjectID, &t.AssigneeID, &t.CreatorID, &t.DueDate, &t.CreatedAt, &t.UpdatedAt); err != nil {
			return nil, 0, err
		}
		tasks = append(tasks, t)
	}
	return tasks, total, nil
}

func (r *TaskRepository) Update(ctx context.Context, task *model.Task) error {
	return r.pool.QueryRow(ctx,
		`UPDATE tasks SET title = $1, description = $2, status = $3, priority = $4, assignee_id = $5, due_date = $6, updated_at = NOW()
		 WHERE id = $7 RETURNING updated_at`,
		task.Title, task.Description, task.Status, task.Priority, task.AssigneeID, task.DueDate, task.ID,
	).Scan(&task.UpdatedAt)
}

func (r *TaskRepository) Delete(ctx context.Context, id uuid.UUID) error {
	_, err := r.pool.Exec(ctx, `DELETE FROM tasks WHERE id = $1`, id)
	return err
}

func (r *TaskRepository) GetStatsByProject(ctx context.Context, projectID uuid.UUID) (*model.TaskStats, error) {
	stats := &model.TaskStats{
		ByStatus:   make(map[string]int),
		ByAssignee: make(map[string]map[string]int),
	}

	rows, err := r.pool.Query(ctx,
		`SELECT status, COUNT(*) FROM tasks WHERE project_id = $1 GROUP BY status`,
		projectID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var status string
		var count int
		if err := rows.Scan(&status, &count); err != nil {
			return nil, err
		}
		stats.ByStatus[status] = count
	}

	rows2, err := r.pool.Query(ctx,
		`SELECT COALESCE(u.name, 'unassigned'), t.status, COUNT(*)
		 FROM tasks t
		 LEFT JOIN users u ON u.id = t.assignee_id
		 WHERE t.project_id = $1
		 GROUP BY u.name, t.status`,
		projectID,
	)
	if err != nil {
		return nil, err
	}
	defer rows2.Close()

	for rows2.Next() {
		var assignee, status string
		var count int
		if err := rows2.Scan(&assignee, &status, &count); err != nil {
			return nil, err
		}
		if stats.ByAssignee[assignee] == nil {
			stats.ByAssignee[assignee] = make(map[string]int)
		}
		stats.ByAssignee[assignee][status] = count
	}

	return stats, nil
}
