package domain

import "time"

type TaskStatus string

const (
	StatusPending   TaskStatus = "pending"
	StatusCompleted TaskStatus = "completed"
)

type Priority int

const (
	PriorityNone Priority = iota
	PriorityLow
	PriorityMedium
	PriorityHigh
)

func (p Priority) String() string {
	switch p {
	case PriorityLow:
		return "Low"
	case PriorityMedium:
		return "Medium"
	case PriorityHigh:
		return "High"
	default:
		return "None"
	}
}

func (p Priority) Icon() string {
	switch p {
	case PriorityLow:
		return "↓"
	case PriorityMedium:
		return "→"
	case PriorityHigh:
		return "↑"
	default:
		return ""
	}
}

var AllPriorities = []Priority{PriorityNone, PriorityLow, PriorityMedium, PriorityHigh}

type Task struct {
	ID          int64
	Title       string
	Description string
	Status      TaskStatus
	Priority    Priority
	CreatedAt   time.Time
	UpdatedAt   time.Time
	CompletedAt *time.Time
	Tags        []string
}

func (t *Task) MarkAsCompleted() {
	now := time.Now()
	t.Status = StatusCompleted
	t.CompletedAt = &now
	t.UpdatedAt = now
}

func (t *Task) MarkAsActive() {
	now := time.Now()
	t.Status = StatusPending
	t.CompletedAt = nil
	t.UpdatedAt = now
}

func (t *Task) IsCompleted() bool {
	return t.Status == StatusCompleted
}
