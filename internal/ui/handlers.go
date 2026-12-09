package ui

import (
	"fmt"
	"os/exec"
	"regexp"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/sithuaung/gtd/internal/domain"
	"github.com/sithuaung/gtd/internal/ui/styles"
	"github.com/sithuaung/gtd/internal/ui/views"
)

// List view handlers
func (m Model) handleListViewKeys(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	key := msg.String()

	// Handle different modes
	switch m.inputMode {
	case NormalMode:
		return m.handleListNormalMode(key)
	case CommandMode:
		return m.handleListCommandMode(key, msg)
	case SearchMode:
		return m.handleListSearchMode(key, msg)
	}

	return m, nil
}

func (m Model) handleListNormalMode(key string) (tea.Model, tea.Cmd) {
	activeTasks, completedTasks := splitTasksByStatus(m.filteredTasks)

	switch key {
	case "q":
		return m, tea.Quit

	case "j", "down":
		// Navigate down within current column
		if m.activeColumn == ActiveColumn {
			if m.cursor < len(activeTasks)-1 {
				m.cursor++
			}
		} else {
			if m.cursor < len(completedTasks)-1 {
				m.cursor++
			}
		}

	case "k", "up":
		// Navigate up within current column
		if m.cursor > 0 {
			m.cursor--
		}

	case "h", "left":
		// Switch to Active column
		if m.activeColumn == CompletedColumn {
			m.activeColumn = ActiveColumn
			// Reset cursor if out of bounds
			if m.cursor >= len(activeTasks) {
				m.cursor = max(0, len(activeTasks)-1)
			}
		}

	case "l", "right":
		// Switch to Completed column
		if m.activeColumn == ActiveColumn {
			m.activeColumn = CompletedColumn
			// Reset cursor if out of bounds
			if m.cursor >= len(completedTasks) {
				m.cursor = max(0, len(completedTasks)-1)
			}
		}

	case "enter":
		// Get the correct task from current column
		var selectedTask *domain.Task
		if m.activeColumn == ActiveColumn && m.cursor < len(activeTasks) {
			selectedTask = &activeTasks[m.cursor]
		} else if m.activeColumn == CompletedColumn && m.cursor < len(completedTasks) {
			selectedTask = &completedTasks[m.cursor]
		}

		if selectedTask != nil {
			m.detailTask = selectedTask
			m.currentView = DetailView
		}

	case "/":
		m.inputMode = SearchMode
		m.searchInput.Focus()
		m.searchInput.SetValue("")
		m.err = nil

	case ":":
		m.inputMode = CommandMode
		m.commandInput.Focus()
		m.commandInput.SetValue("")
		m.err = nil

	case "?":
		m.currentView = HelpView
	}

	return m, nil
}

func (m Model) handleListCommandMode(key string, msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd

	switch key {
	case "esc":
		m.inputMode = NormalMode
		m.commandInput.Blur()
		m.commandInput.SetValue("")
		m.err = nil

	case "enter":
		command := m.commandInput.Value()
		m.commandInput.SetValue("")
		m.commandInput.Blur()
		m.inputMode = NormalMode

		return m.executeCommand(command)

	case "tab":
		// Tab completion for commands
		currentValue := m.commandInput.Value()
		completion := completeCommand(currentValue)
		if completion != "" {
			m.commandInput.SetValue(completion)
			m.commandInput.CursorEnd()
		}

	default:
		m.commandInput, cmd = m.commandInput.Update(msg)
	}

	return m, cmd
}

func (m Model) handleListSearchMode(key string, msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd

	switch key {
	case "esc":
		m.inputMode = NormalMode
		m.searchInput.Blur()
		m.searchInput.SetValue("")
		m.filteredTasks = m.tasks
		m.cursor = 0
		m.err = nil

	case "enter":
		m.inputMode = NormalMode
		m.searchInput.Blur()

	default:
		m.searchInput, cmd = m.searchInput.Update(msg)
		query := m.searchInput.Value()
		return m.performSearch(query), cmd
	}

	return m, cmd
}

func (m Model) executeCommand(command string) (tea.Model, tea.Cmd) {
	switch command {
	case "new-task":
		m.currentView = NewTaskView
		m.newTaskFormField = 0
		m.newTaskTitle.SetValue("")
		m.newTaskDescription.SetValue("")
		m.newTaskTitle.Focus()
		m.newTaskDescription.Blur()
		m.err = nil

	case "edit":
		// Get the currently selected task
		activeTasks, completedTasks := splitTasksByStatus(m.filteredTasks)

		var selectedTask *domain.Task
		if m.activeColumn == ActiveColumn && m.cursor < len(activeTasks) {
			selectedTask = &activeTasks[m.cursor]
		} else if m.activeColumn == CompletedColumn && m.cursor < len(completedTasks) {
			selectedTask = &completedTasks[m.cursor]
		}

		if selectedTask == nil {
			m.err = fmt.Errorf("no task selected")
			return m, nil
		}

		// Populate edit form with current task data
		m.editTaskID = selectedTask.ID
		m.editTaskTitle.SetValue(selectedTask.Title)
		m.editTaskDescription.SetValue(selectedTask.Description)
		m.editTaskPriority = selectedTask.Priority
		m.editTaskFormField = 0
		m.editTaskTitle.Focus()
		m.editTaskDescription.Blur()
		m.currentView = EditTaskView
		m.err = nil

	case "done":
		// Separate tasks by status to find the correct one
		activeTasks, completedTasks := splitTasksByStatus(m.filteredTasks)

		// Get task from current column
		var taskID int64
		if m.activeColumn == ActiveColumn && m.cursor < len(activeTasks) {
			taskID = activeTasks[m.cursor].ID
		} else if m.activeColumn == CompletedColumn && m.cursor < len(completedTasks) {
			taskID = completedTasks[m.cursor].ID
		} else {
			m.err = fmt.Errorf("no task selected")
			return m, nil
		}

		if err := m.taskUsecase.MarkAsCompleted(taskID); err != nil {
			m.err = err
		} else {
			m.message = "Task marked as completed"
			return m, m.loadTasks
		}

	case "undone":
		// Separate tasks by status to find the correct one
		activeTasks, completedTasks := splitTasksByStatus(m.filteredTasks)

		// Get task from current column
		var taskID int64
		if m.activeColumn == ActiveColumn && m.cursor < len(activeTasks) {
			taskID = activeTasks[m.cursor].ID
		} else if m.activeColumn == CompletedColumn && m.cursor < len(completedTasks) {
			taskID = completedTasks[m.cursor].ID
		} else {
			m.err = fmt.Errorf("no task selected")
			return m, nil
		}

		if err := m.taskUsecase.MarkAsActive(taskID); err != nil {
			m.err = err
		} else {
			m.message = "Task marked as active"
			return m, m.loadTasks
		}

	case "truncate-completed-task":
		count, err := m.taskUsecase.TruncateCompletedTasks()
		if err != nil {
			m.err = err
		} else {
			if count == 0 {
				m.message = "No completed tasks to delete"
			} else if count == 1 {
				m.message = "Deleted 1 completed task"
			} else {
				m.message = fmt.Sprintf("Deleted %d completed tasks", count)
			}
			// Reset cursor and column
			m.cursor = 0
			m.activeColumn = ActiveColumn
			return m, m.loadTasks
		}

	default:
		m.err = fmt.Errorf("unknown command: %s", command)
	}

	return m, nil
}

func splitTasksByStatus(tasks []domain.Task) ([]domain.Task, []domain.Task) {
	var activeTasks, completedTasks []domain.Task
	for _, task := range tasks {
		if task.IsCompleted() {
			completedTasks = append(completedTasks, task)
		} else {
			activeTasks = append(activeTasks, task)
		}
	}
	domain.SortTasksByPriorityDesc(activeTasks)
	return activeTasks, completedTasks
}

func (m Model) performSearch(query string) Model {
	if query == "" {
		m.filteredTasks = m.tasks
	} else {
		tasks, err := m.taskUsecase.SearchTasks(query)
		if err != nil {
			m.err = err
		} else {
			m.filteredTasks = tasks
		}
	}
	m.cursor = 0
	return m
}

// Detail view handlers
func (m Model) handleDetailViewKeys(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	key := msg.String()

	switch key {
	case "esc", "q":
		m.currentView = ListView
		m.detailTask = nil
	case "o":
		if m.detailTask != nil {
			if url := urlPattern.FindString(m.detailTask.Description); url != "" {
				openURL(url)
			}
		}
	}

	return m, nil
}

var urlPattern = regexp.MustCompile(`https?://\S+`)

var larkPattern = regexp.MustCompile(`^https?://[^/]*(larksuite\.com|larkoffice\.com|feishu\.cn)/`)

func openURL(url string) {
	if larkPattern.MatchString(url) {
		// Fall back to the browser if the Lark app isn't installed.
		if exec.Command("open", "-b", "com.larksuite.larkApp", url).Run() == nil {
			return
		}
	}
	_ = exec.Command("open", url).Start()
}

// Help view handlers
func (m Model) handleHelpViewKeys(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	key := msg.String()

	switch key {
	case "esc", "q", "?":
		m.currentView = ListView
	}

	return m, nil
}

// New task view handlers
func (m Model) handleNewTaskViewKeys(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	key := msg.String()
	var cmd tea.Cmd

	switch key {
	case "esc":
		m.currentView = ListView
		m.newTaskTitle.SetValue("")
		m.newTaskDescription.SetValue("")
		m.newTaskPriority = domain.PriorityNone
		m.newTaskFormField = 0
		m.err = nil

	case "enter":
		switch m.newTaskFormField {
		case 0:
			// Move to description field
			m.newTaskFormField = 1
			m.newTaskTitle.Blur()
			m.newTaskDescription.Focus()
		case 1:
			// Move to priority field
			m.newTaskFormField = 2
			m.newTaskDescription.Blur()
		case 2:
			// Create task
			title := m.newTaskTitle.Value()
			description := m.newTaskDescription.Value()

			if _, err := m.taskUsecase.CreateTask(title, description, m.newTaskPriority, nil); err != nil {
				m.err = err
			} else {
				m.message = "Task created successfully"
				m.currentView = ListView
				m.newTaskTitle.SetValue("")
				m.newTaskDescription.SetValue("")
				m.newTaskPriority = domain.PriorityNone
				m.newTaskFormField = 0
				return m, m.loadTasks
			}
		}

	case "tab":
		switch m.newTaskFormField {
		case 0:
			m.newTaskFormField = 1
			m.newTaskTitle.Blur()
			m.newTaskDescription.Focus()
		case 1:
			m.newTaskFormField = 2
			m.newTaskDescription.Blur()
		case 2:
			m.newTaskFormField = 0
			m.newTaskTitle.Focus()
		}

	default:
		// Handle priority field navigation or text input
		if m.newTaskFormField == 2 {
			// On priority field - handle arrow keys
			switch key {
			case "left", "h":
				if m.newTaskPriority > domain.PriorityNone {
					m.newTaskPriority--
				} else {
					m.newTaskPriority = domain.PriorityHigh
				}
			case "right", "l":
				if m.newTaskPriority < domain.PriorityHigh {
					m.newTaskPriority++
				} else {
					m.newTaskPriority = domain.PriorityNone
				}
			}
		} else {
			// On text fields - pass all keys to text input
			switch m.newTaskFormField {
			case 0:
				m.newTaskTitle, cmd = m.newTaskTitle.Update(msg)
			case 1:
				m.newTaskDescription, cmd = m.newTaskDescription.Update(msg)
			}
		}
	}

	return m, cmd
}

// Edit task view handlers
func (m Model) handleEditTaskViewKeys(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	key := msg.String()
	var cmd tea.Cmd

	switch key {
	case "esc":
		m.currentView = ListView
		m.editTaskTitle.SetValue("")
		m.editTaskDescription.SetValue("")
		m.editTaskPriority = domain.PriorityNone
		m.editTaskFormField = 0
		m.editTaskID = 0
		m.err = nil

	case "enter":
		switch m.editTaskFormField {
		case 0:
			// Move to description field
			m.editTaskFormField = 1
			m.editTaskTitle.Blur()
			m.editTaskDescription.Focus()
		case 1:
			// Move to priority field
			m.editTaskFormField = 2
			m.editTaskDescription.Blur()
		case 2:
			// Save task
			title := m.editTaskTitle.Value()
			description := m.editTaskDescription.Value()

			// Get the task and update it
			task, err := m.taskUsecase.GetTask(m.editTaskID)
			if err != nil {
				m.err = err
				return m, nil
			}

			task.Title = title
			task.Description = description
			task.Priority = m.editTaskPriority

			if err := m.taskUsecase.UpdateTask(task); err != nil {
				m.err = err
			} else {
				m.message = "Task updated successfully"
				m.currentView = ListView
				m.editTaskTitle.SetValue("")
				m.editTaskDescription.SetValue("")
				m.editTaskPriority = domain.PriorityNone
				m.editTaskFormField = 0
				m.editTaskID = 0
				return m, m.loadTasks
			}
		}

	case "tab":
		switch m.editTaskFormField {
		case 0:
			m.editTaskFormField = 1
			m.editTaskTitle.Blur()
			m.editTaskDescription.Focus()
		case 1:
			m.editTaskFormField = 2
			m.editTaskDescription.Blur()
		case 2:
			m.editTaskFormField = 0
			m.editTaskTitle.Focus()
		}

	default:
		// Handle priority field navigation or text input
		if m.editTaskFormField == 2 {
			// On priority field - handle arrow keys
			switch key {
			case "left", "h":
				if m.editTaskPriority > domain.PriorityNone {
					m.editTaskPriority--
				} else {
					m.editTaskPriority = domain.PriorityHigh
				}
			case "right", "l":
				if m.editTaskPriority < domain.PriorityHigh {
					m.editTaskPriority++
				} else {
					m.editTaskPriority = domain.PriorityNone
				}
			}
		} else {
			// On text fields - pass all keys to text input
			switch m.editTaskFormField {
			case 0:
				m.editTaskTitle, cmd = m.editTaskTitle.Update(msg)
			case 1:
				m.editTaskDescription, cmd = m.editTaskDescription.Update(msg)
			}
		}
	}

	return m, cmd
}

// Render methods
func (m Model) renderListView() string {
	return views.RenderListView(m.filteredTasks, m.cursor, int(m.activeColumn), m.width, m.height)
}

func (m Model) renderDetailView() string {
	return views.RenderDetailView(m.detailTask, m.width, m.height)
}

func (m Model) renderHelpView() string {
	return views.RenderHelpView(m.helpContent, m.width, m.height)
}

func (m Model) renderNewTaskView() string {
	return views.RenderNewTaskView(m.newTaskTitle, m.newTaskDescription, m.newTaskPriority, m.newTaskFormField, m.width, m.height)
}

func (m Model) renderEditTaskView() string {
	return views.RenderEditTaskView(m.editTaskTitle, m.editTaskDescription, m.editTaskPriority, m.editTaskFormField, m.width, m.height)
}

func generateHelpContent() string {
	var b strings.Builder

	b.WriteString(styles.HelpTitleStyle.Render("GTD - Golang Todo"))
	b.WriteString("\n\n")

	b.WriteString(styles.HelpKeyStyle.Render("Normal Mode") + "\n")
	b.WriteString("  j/k or ↓/↑  Navigate up/down within column\n")
	b.WriteString("  h/l or ←/→  Switch between Active/Completed columns\n")
	b.WriteString("  enter       View task details\n")
	b.WriteString("  /           Enter search mode\n")
	b.WriteString("  :           Enter command mode\n")
	b.WriteString("  ?           Show this help\n")
	b.WriteString("  q           Quit application\n\n")

	b.WriteString(styles.HelpKeyStyle.Render("Command Mode") + "\n")
	b.WriteString("  :new-task                 Create a new task\n")
	b.WriteString("  :edit                     Edit selected task\n")
	b.WriteString("  :done                     Mark task as completed\n")
	b.WriteString("  :undone                   Mark task as active\n")
	b.WriteString("  :truncate-completed-task  Delete all completed tasks\n")
	b.WriteString("  tab                       Auto-complete command\n")
	b.WriteString("  enter                     Execute command\n")
	b.WriteString("  esc                       Cancel\n\n")

	b.WriteString(styles.HelpKeyStyle.Render("Search Mode") + "\n")
	b.WriteString("  Type to search tasks in real-time\n")
	b.WriteString("  enter       Apply filter\n")
	b.WriteString("  esc         Clear search\n\n")

	b.WriteString(styles.HelpKeyStyle.Render("Detail View") + "\n")
	b.WriteString("  esc         Return to list view\n")

	return b.String()
}

// Available commands for tab completion
var availableCommands = []string{
	"new-task",
	"edit",
	"done",
	"undone",
	"truncate-completed-task",
}

// completeCommand attempts to auto-complete a partial command
func completeCommand(partial string) string {
	if partial == "" {
		return ""
	}

	// Find all matching commands
	var matches []string
	for _, cmd := range availableCommands {
		if strings.HasPrefix(cmd, partial) {
			matches = append(matches, cmd)
		}
	}

	// Return the first match (or empty if no matches)
	if len(matches) > 0 {
		return matches[0]
	}

	return ""
}
