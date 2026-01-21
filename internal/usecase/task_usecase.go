package usecase

import (
	"fmt"
	"strings"
	"time"

	"github.com/sithuaung/gtd/internal/domain"
)

type TaskUsecase struct {
	repo domain.TaskRepository
}

func NewTaskUsecase(repo domain.TaskRepository) *TaskUsecase {
	return &TaskUsecase{repo: repo}
}

func (u *TaskUsecase) CreateTask(title, description string, priority domain.Priority, tags []string) (*domain.Task, error) {
	title = strings.TrimSpace(title)
	if title == "" {
		return nil, fmt.Errorf("task title cannot be empty")
	}

	now := time.Now()
	task := &domain.Task{
		Title:       title,
		Description: strings.TrimSpace(description),
		Status:      domain.StatusPending,
		Priority:    priority,
		CreatedAt:   now,
		UpdatedAt:   now,
		Tags:        tags,
	}

	if err := u.repo.Create(task); err != nil {
		return nil, fmt.Errorf("failed to create task: %w", err)
	}

	return task, nil
}

func (u *TaskUsecase) GetTask(id int64) (*domain.Task, error) {
	return u.repo.GetByID(id)
}

func (u *TaskUsecase) ListTasks(statusFilter *domain.TaskStatus) ([]domain.Task, error) {
	filter := domain.TaskFilter{
		Status: statusFilter,
	}
	return u.repo.List(filter)
}

func (u *TaskUsecase) ListAllTasks() ([]domain.Task, error) {
	return u.repo.List(domain.TaskFilter{})
}

func (u *TaskUsecase) MarkAsCompleted(id int64) error {
	task, err := u.repo.GetByID(id)
	if err != nil {
		return fmt.Errorf("failed to get task: %w", err)
	}

	if task.IsCompleted() {
		return fmt.Errorf("task is already completed")
	}

	task.MarkAsCompleted()

	if err := u.repo.Update(task); err != nil {
		return fmt.Errorf("failed to update task: %w", err)
	}

	return nil
}

func (u *TaskUsecase) MarkAsActive(id int64) error {
	task, err := u.repo.GetByID(id)
	if err != nil {
		return fmt.Errorf("failed to get task: %w", err)
	}

	if !task.IsCompleted() {
		return fmt.Errorf("task is already active")
	}

	task.MarkAsActive()

	if err := u.repo.Update(task); err != nil {
		return fmt.Errorf("failed to update task: %w", err)
	}

	return nil
}

func (u *TaskUsecase) UpdateTask(task *domain.Task) error {
	if strings.TrimSpace(task.Title) == "" {
		return fmt.Errorf("task title cannot be empty")
	}

	task.UpdatedAt = time.Now()

	if err := u.repo.Update(task); err != nil {
		return fmt.Errorf("failed to update task: %w", err)
	}

	return nil
}

func (u *TaskUsecase) DeleteTask(id int64) error {
	return u.repo.Delete(id)
}

func (u *TaskUsecase) SearchTasks(query string) ([]domain.Task, error) {
	return u.repo.Search(query)
}

func (u *TaskUsecase) TruncateCompletedTasks() (int, error) {
	// Get all completed tasks
	completedStatus := domain.StatusCompleted
	filter := domain.TaskFilter{
		Status: &completedStatus,
	}

	completedTasks, err := u.repo.List(filter)
	if err != nil {
		return 0, fmt.Errorf("failed to list completed tasks: %w", err)
	}

	// Delete each completed task
	count := 0
	for _, task := range completedTasks {
		if err := u.repo.Delete(task.ID); err != nil {
			return count, fmt.Errorf("failed to delete task %d: %w", task.ID, err)
		}
		count++
	}

	return count, nil
}
