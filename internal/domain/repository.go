package domain

type TaskFilter struct {
	Status   *TaskStatus
	Priority *Priority
	Limit    int
	Offset   int
}

type TaskRepository interface {
	Create(task *Task) error
	GetByID(id int64) (*Task, error)
	List(filter TaskFilter) ([]Task, error)
	Update(task *Task) error
	Delete(id int64) error
	Search(query string) ([]Task, error)
}
