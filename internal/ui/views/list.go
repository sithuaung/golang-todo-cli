package views

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/sithuaung/gtd/internal/domain"
	"github.com/sithuaung/gtd/internal/ui/styles"
)

func RenderListView(tasks []domain.Task, cursor int, activeColumn int, width int, height int) string {
	if len(tasks) == 0 {
		contentWidth := max((width*2)/3, 80)

		emptyContent := styles.InfoStyle.Render("No tasks found. Press ':new-task' to create one.")
		borderedEmpty := styles.BorderStyle.
			Width(contentWidth - 4).
			MarginTop(2).
			Render(emptyContent)

		return lipgloss.Place(
			width,
			height,
			lipgloss.Center,
			lipgloss.Top,
			borderedEmpty,
		)
	}

	// Separate tasks by status
	var activeTasks, completedTasks []domain.Task

	for _, task := range tasks {
		if task.IsCompleted() {
			completedTasks = append(completedTasks, task)
		} else {
			activeTasks = append(activeTasks, task)
		}
	}

	// Calculate content width (2/3 of screen, minimum 80)
	contentWidth := max((width*2)/3, 100)
	columnWidth := (contentWidth - 4) / 2 // Split into two columns with gap

	// Constants for column types (0 = Active, 1 = Completed)
	const (
		activeColType    = 0
		completedColType = 1
	)

	// Build Active Tasks column
	var activeColBuilder strings.Builder

	// Header
	activeHeader := styles.DetailTitleStyle.Render(fmt.Sprintf("Active Tasks (%d)", len(activeTasks)))
	activeColBuilder.WriteString(activeHeader + "\n\n")

	// Tasks
	if len(activeTasks) == 0 {
		activeColBuilder.WriteString(styles.InfoStyle.Render("No active tasks") + "\n")
	} else {
		for i, task := range activeTasks {
			isSelected := activeColumn == activeColType && cursor == i
			taskLine := fmt.Sprintf("%d. %s", i+1, renderTaskItemSimple(task, isSelected))
			activeColBuilder.WriteString(taskLine + "\n")
		}
	}

	// Build Completed Tasks column
	var completedColBuilder strings.Builder

	// Header
	completedHeader := styles.DetailTitleStyle.Render(fmt.Sprintf("Completed Tasks (%d)", len(completedTasks)))
	completedColBuilder.WriteString(completedHeader + "\n\n")

	// Tasks
	if len(completedTasks) == 0 {
		completedColBuilder.WriteString(styles.InfoStyle.Render("No completed tasks") + "\n")
	} else {
		for i, task := range completedTasks {
			isSelected := activeColumn == completedColType && cursor == i
			taskLine := fmt.Sprintf("%d. %s", i+1, renderTaskItemSimple(task, isSelected))
			completedColBuilder.WriteString(taskLine + "\n")
		}
	}

	// Style each column
	activeColStyle := lipgloss.NewStyle().
		Width(columnWidth).
		Padding(0, 1)

	completedColStyle := lipgloss.NewStyle().
		Width(columnWidth).
		Padding(0, 1)

	activeRendered := activeColStyle.Render(activeColBuilder.String())
	completedRendered := completedColStyle.Render(completedColBuilder.String())

	// Join columns side by side
	twoColumns := lipgloss.JoinHorizontal(
		lipgloss.Top,
		activeRendered,
		completedRendered,
	)

	// Wrap with border
	bordered := styles.BorderStyle.
		Width(contentWidth).
		MarginTop(2).
		Render(twoColumns)

	// Center the content
	return lipgloss.Place(
		width,
		height,
		lipgloss.Center,
		lipgloss.Top,
		bordered,
	)
}

func renderTaskItemSimple(task domain.Task, selected bool) string {
	// Status indicator
	var statusIcon string
	if task.IsCompleted() {
		statusIcon = "✓"
	} else {
		statusIcon = "○"
	}

	// Priority indicator
	priorityIcon := task.Priority.Icon()
	var priorityPart string
	if priorityIcon != "" {
		priorityPart = " " + priorityIcon
	}

	// Build content
	content := fmt.Sprintf("%s %s%s", statusIcon, task.Title, priorityPart)

	// Apply styling
	if selected {
		return styles.TaskItemSelectedStyle.Render(content)
	} else if task.IsCompleted() {
		return styles.TaskCompletedStyle.Render(content)
	}
	return content
}

