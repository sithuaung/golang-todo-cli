package sqlite

const (
	queryInsertTask = `
		INSERT INTO tasks (title, description, status, priority, tags)
		VALUES (?, ?, ?, ?, ?)
	`

	queryGetTaskByID = `
		SELECT id, title, description, status, priority, created_at, updated_at, completed_at, tags
		FROM tasks
		WHERE id = ?
	`

	queryListTasks = `
		SELECT id, title, description, status, priority, created_at, updated_at, completed_at, tags
		FROM tasks
		WHERE 1=1
	`

	queryUpdateTask = `
		UPDATE tasks
		SET title = ?, description = ?, status = ?, priority = ?, updated_at = ?, completed_at = ?, tags = ?
		WHERE id = ?
	`

	queryDeleteTask = `
		DELETE FROM tasks WHERE id = ?
	`

	querySearchTasks = `
		SELECT tasks.id, tasks.title, tasks.description, tasks.status, tasks.priority,
		       tasks.created_at, tasks.updated_at, tasks.completed_at, tasks.tags
		FROM tasks
		JOIN tasks_fts ON tasks.id = tasks_fts.rowid
		WHERE tasks_fts MATCH ?
		ORDER BY tasks.created_at DESC
	`
)
