package sqlite

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/sithuaung/gtd/internal/domain"
	_ "github.com/mattn/go-sqlite3"
)

type DB struct {
	*sql.DB
}

type TaskRepository struct {
	db *DB
}

func NewTaskRepository(dbPath string) (*TaskRepository, error) {
	// Ensure the database directory exists
	dbDir := filepath.Dir(dbPath)
	if err := os.MkdirAll(dbDir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create database directory: %w", err)
	}

	// Open database connection
	sqlDB, err := sql.Open("sqlite3", dbPath)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	db := &DB{sqlDB}

	// Run migrations
	if err := runMigrations(db); err != nil {
		sqlDB.Close()
		return nil, fmt.Errorf("failed to run migrations: %w", err)
	}

	return &TaskRepository{db: db}, nil
}

func (r *TaskRepository) Close() error {
	return r.db.Close()
}

func (r *TaskRepository) Create(task *domain.Task) error {
	tags, err := json.Marshal(task.Tags)
	if err != nil {
		return fmt.Errorf("failed to marshal tags: %w", err)
	}

	result, err := r.db.Exec(
		queryInsertTask,
		task.Title,
		task.Description,
		task.Status,
		task.Priority,
		string(tags),
	)
	if err != nil {
		return fmt.Errorf("failed to insert task: %w", err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		return fmt.Errorf("failed to get last insert id: %w", err)
	}

	task.ID = id
	return nil
}

func (r *TaskRepository) GetByID(id int64) (*domain.Task, error) {
	var task domain.Task
	var tagsJSON string
	var completedAt sql.NullTime

	err := r.db.QueryRow(queryGetTaskByID, id).Scan(
		&task.ID,
		&task.Title,
		&task.Description,
		&task.Status,
		&task.Priority,
		&task.CreatedAt,
		&task.UpdatedAt,
		&completedAt,
		&tagsJSON,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("task not found")
		}
		return nil, fmt.Errorf("failed to get task: %w", err)
	}

	if completedAt.Valid {
		task.CompletedAt = &completedAt.Time
	}

	if tagsJSON != "" {
		if err := json.Unmarshal([]byte(tagsJSON), &task.Tags); err != nil {
			return nil, fmt.Errorf("failed to unmarshal tags: %w", err)
		}
	}

	return &task, nil
}

func (r *TaskRepository) List(filter domain.TaskFilter) ([]domain.Task, error) {
	query := queryListTasks
	var args []interface{}

	// Add status filter if provided
	if filter.Status != nil {
		query += " AND status = ?"
		args = append(args, *filter.Status)
	}

	// Add priority filter if provided
	if filter.Priority != nil {
		query += " AND priority = ?"
		args = append(args, *filter.Priority)
	}

	// Add ordering
	query += " ORDER BY created_at DESC"

	// Add limit and offset
	if filter.Limit > 0 {
		query += " LIMIT ?"
		args = append(args, filter.Limit)
	}
	if filter.Offset > 0 {
		query += " OFFSET ?"
		args = append(args, filter.Offset)
	}

	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to list tasks: %w", err)
	}
	defer rows.Close()

	return r.scanTasks(rows)
}

func (r *TaskRepository) Update(task *domain.Task) error {
	tags, err := json.Marshal(task.Tags)
	if err != nil {
		return fmt.Errorf("failed to marshal tags: %w", err)
	}

	var completedAt interface{}
	if task.CompletedAt != nil {
		completedAt = *task.CompletedAt
	}

	_, err = r.db.Exec(
		queryUpdateTask,
		task.Title,
		task.Description,
		task.Status,
		task.Priority,
		task.UpdatedAt,
		completedAt,
		string(tags),
		task.ID,
	)
	if err != nil {
		return fmt.Errorf("failed to update task: %w", err)
	}

	return nil
}

func (r *TaskRepository) Delete(id int64) error {
	_, err := r.db.Exec(queryDeleteTask, id)
	if err != nil {
		return fmt.Errorf("failed to delete task: %w", err)
	}
	return nil
}

func (r *TaskRepository) Search(query string) ([]domain.Task, error) {
	// Escape special FTS5 characters and prepare query
	query = strings.TrimSpace(query)
	if query == "" {
		return r.List(domain.TaskFilter{})
	}

	// Add wildcard for prefix matching
	ftsQuery := query + "*"

	rows, err := r.db.Query(querySearchTasks, ftsQuery)
	if err != nil {
		return nil, fmt.Errorf("failed to search tasks: %w", err)
	}
	defer rows.Close()

	return r.scanTasks(rows)
}

func (r *TaskRepository) scanTasks(rows *sql.Rows) ([]domain.Task, error) {
	var tasks []domain.Task

	for rows.Next() {
		var task domain.Task
		var tagsJSON string
		var completedAt sql.NullTime

		err := rows.Scan(
			&task.ID,
			&task.Title,
			&task.Description,
			&task.Status,
			&task.Priority,
			&task.CreatedAt,
			&task.UpdatedAt,
			&completedAt,
			&tagsJSON,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan task: %w", err)
		}

		if completedAt.Valid {
			task.CompletedAt = &completedAt.Time
		}

		if tagsJSON != "" {
			if err := json.Unmarshal([]byte(tagsJSON), &task.Tags); err != nil {
				return nil, fmt.Errorf("failed to unmarshal tags: %w", err)
			}
		}

		tasks = append(tasks, task)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating rows: %w", err)
	}

	return tasks, nil
}
