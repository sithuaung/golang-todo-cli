package ui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/sithuaung/gtd/internal/domain"
	"github.com/sithuaung/gtd/internal/ui/styles"
	"github.com/sithuaung/gtd/internal/usecase"
)

type ColumnType int

const (
	ActiveColumn ColumnType = iota
	CompletedColumn
)

type Model struct {
	taskUsecase   *usecase.TaskUsecase
	currentView   ViewType
	inputMode     InputMode
	tasks         []domain.Task
	filteredTasks []domain.Task
	cursor        int
	activeColumn  ColumnType
	width         int
	height        int
	err           error
	message       string
	keyMap        KeyMap

	// Input components
	commandInput textinput.Model
	searchInput  textinput.Model

	// New task form
	newTaskTitle       textinput.Model
	newTaskDescription textinput.Model
	newTaskPriority    domain.Priority
	newTaskFormField   int // 0=title, 1=description, 2=priority

	// Edit task form
	editTaskID          int64
	editTaskTitle       textinput.Model
	editTaskDescription textinput.Model
	editTaskPriority    domain.Priority
	editTaskFormField   int // 0=title, 1=description, 2=priority

	// Detail view
	detailTask *domain.Task

	// Help view content
	helpContent string
}

func NewModel(taskUsecase *usecase.TaskUsecase) Model {
	commandInput := textinput.New()
	commandInput.Placeholder = "command"
	commandInput.Prompt = ":"

	searchInput := textinput.New()
	searchInput.Placeholder = "search..."
	searchInput.Prompt = "/"

	titleInput := textinput.New()
	titleInput.Placeholder = "Task title"
	titleInput.Prompt = "> "
	titleInput.Focus()

	descInput := textinput.New()
	descInput.Placeholder = "Task description (optional)"
	descInput.Prompt = "> "

	editTitleInput := textinput.New()
	editTitleInput.Placeholder = "Task title"
	editTitleInput.Prompt = "> "

	editDescInput := textinput.New()
	editDescInput.Placeholder = "Task description (optional)"
	editDescInput.Prompt = "> "

	return Model{
		taskUsecase:         taskUsecase,
		currentView:         ListView,
		inputMode:           NormalMode,
		tasks:               []domain.Task{},
		filteredTasks:       []domain.Task{},
		cursor:              0,
		activeColumn:        ActiveColumn,
		keyMap:              DefaultKeyMap(),
		commandInput:        commandInput,
		searchInput:         searchInput,
		newTaskTitle:        titleInput,
		newTaskDescription:  descInput,
		newTaskFormField:    0,
		editTaskTitle:       editTitleInput,
		editTaskDescription: editDescInput,
		editTaskFormField:   0,
		helpContent:         generateHelpContent(),
	}
}

func (m Model) Init() tea.Cmd {
	return m.loadTasks
}

type tasksLoadedMsg struct {
	tasks []domain.Task
}

type errorMsg struct {
	err error
}

type successMsg struct {
	message string
}

func (m Model) loadTasks() tea.Msg {
	tasks, err := m.taskUsecase.ListAllTasks()
	if err != nil {
		return errorMsg{err: err}
	}
	return tasksLoadedMsg{tasks: tasks}
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		return m, nil

	case tasksLoadedMsg:
		m.tasks = msg.tasks
		m.filteredTasks = msg.tasks
		if m.cursor >= len(m.filteredTasks) {
			m.cursor = max(0, len(m.filteredTasks)-1)
		}
		return m, nil

	case errorMsg:
		m.err = msg.err
		m.message = ""
		return m, nil

	case successMsg:
		m.message = msg.message
		m.err = nil
		return m, nil

	case tea.KeyMsg:
		return m.handleKeyPress(msg)
	}

	return m, nil
}

func (m Model) handleKeyPress(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	key := msg.String()

	// Handle quit (works in any mode except when typing)
	if key == "ctrl+c" {
		return m, tea.Quit
	}

	// Route based on current view and mode
	switch m.currentView {
	case ListView:
		return m.handleListViewKeys(msg)
	case DetailView:
		return m.handleDetailViewKeys(msg)
	case HelpView:
		return m.handleHelpViewKeys(msg)
	case NewTaskView:
		return m.handleNewTaskViewKeys(msg)
	case EditTaskView:
		return m.handleEditTaskViewKeys(msg)
	}

	return m, nil
}

func (m Model) View() string {
	if m.width == 0 {
		return "Loading..."
	}

	const topOffset = 0

	var content string
	switch m.currentView {
	case ListView:
		content = m.renderListView()
	case DetailView:
		content = m.renderDetailView()
	case HelpView:
		content = m.renderHelpView()
	case NewTaskView:
		content = m.renderNewTaskView()
	case EditTaskView:
		content = m.renderEditTaskView()
	}

	statusBar := m.renderStatusBar()

	availableHeight := m.height - lipgloss.Height(statusBar) - topOffset
	if availableHeight < 0 {
		availableHeight = 0
	}
	content = lipgloss.NewStyle().Height(availableHeight).Render(content)

	topSpacer := lipgloss.NewStyle().Height(topOffset).Render("")
	page := lipgloss.JoinVertical(lipgloss.Left, topSpacer, content, statusBar)
	return page
}

func (m Model) renderStatusBar() string {
	var left string

	switch m.inputMode {
	case NormalMode:
		modeText := styles.ModeNormalStyle.Render("NORMAL")
		left = fmt.Sprintf("%s  %d tasks", modeText, len(m.filteredTasks))
	case CommandMode:
		modeText := styles.ModeCommandStyle.Render("COMMAND")
		left = fmt.Sprintf("%s %s", modeText, m.commandInput.View())
	case SearchMode:
		modeText := styles.ModeSearchStyle.Render("SEARCH")
		left = fmt.Sprintf("%s %s", modeText, m.searchInput.View())
	}

	right := " ? for help | q to quit "

	// Show error or success message
	var messageStr string
	if m.err != nil {
		messageStr = styles.ErrorStyle.Render(fmt.Sprintf(" Error: %s ", m.err.Error()))
	} else if m.message != "" {
		messageStr = styles.SuccessStyle.Render(fmt.Sprintf(" %s ", m.message))
	}

	// Calculate spacing
	leftWidth := lipgloss.Width(left)
	rightWidth := lipgloss.Width(right)
	messageWidth := lipgloss.Width(messageStr)
	spaces := m.width - leftWidth - rightWidth - messageWidth

	if spaces < 0 {
		spaces = 0
	}

	statusContent := left + messageStr + strings.Repeat(" ", spaces) + right
	return styles.StatusBarStyle.Width(m.width).Render(statusContent)
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}
