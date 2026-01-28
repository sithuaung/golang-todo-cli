package views

import (
	"fmt"
	"strings"
	"time"

	"github.com/charmbracelet/lipgloss"
	"github.com/sithuaung/gtd/internal/domain"
	"github.com/sithuaung/gtd/internal/ui/styles"
)

// Column widths for the table
const (
	statusCol   = 4
	priorityCol = 10
	dateCol     = 12
)

func RenderListView(tasks []domain.Task, cursor int, activeColumn int, width int, height int) string {
	contentWidth := max((width*2)/3, 90)
	if (width-contentWidth)%2 != 0 {
		contentWidth--
	}

	if len(tasks) == 0 {
		return renderEmptyState(width, height, contentWidth)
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
	domain.SortTasksByPriorityDesc(activeTasks)

	var content strings.Builder

	// Render Active Tasks section
	content.WriteString(renderTableSection(
		"Active Tasks",
		activeTasks,
		cursor,
		activeColumn == 0, // isActiveSection
		contentWidth-6,
	))

	content.WriteString("\n")

	// Render Completed Tasks section
	content.WriteString(renderTableSection(
		"Completed Tasks",
		completedTasks,
		cursor,
		activeColumn == 1, // isActiveSection
		contentWidth-6,
	))

	// Wrap with border
	bordered := styles.BorderStyle.
		Width(contentWidth).
		MarginTop(1).
		Render(content.String())

	return lipgloss.Place(
		width,
		height,
		lipgloss.Center,
		lipgloss.Center,
		bordered,
	)
}

func renderEmptyState(width, height, contentWidth int) string {
	var content strings.Builder

	title := styles.SectionTitleStyle.Render("Welcome to GTD")
	content.WriteString(title + "\n\n")

	content.WriteString(styles.InfoStyle.Render("No tasks yet. Get started with these commands:") + "\n\n")

	// Command table
	commands := []struct {
		key  string
		desc string
	}{
		{":new-task", "Create a new task"},
		{"j / k", "Navigate up/down"},
		{"h / l", "Switch columns"},
		{"Enter", "View task details"},
		{":done", "Mark task as complete"},
		{":undone", "Mark task as active"},
		{"?", "Show help"},
		{"q", "Quit"},
	}

	for _, cmd := range commands {
		keyStyle := styles.HelpKeyStyle.Width(16).Render(cmd.key)
		descStyle := styles.HelpDescStyle.Render(cmd.desc)
		fmt.Fprintf(&content, "  %s  %s\n", keyStyle, descStyle)
	}

	borderedEmpty := styles.BorderStyle.
		Width(contentWidth - 4).
		MarginTop(2).
		Render(content.String())

	return lipgloss.Place(
		width,
		height,
		lipgloss.Center,
		lipgloss.Center,
		borderedEmpty,
	)
}

func renderTableSection(title string, tasks []domain.Task, cursor int, isActiveSection bool, tableWidth int) string {
	var content strings.Builder

	// Section title with count
	titleWithCount := fmt.Sprintf("%s (%d)", title, len(tasks))
	content.WriteString(styles.SectionTitleStyle.Render(titleWithCount) + "\n")

	if len(tasks) == 0 {
		content.WriteString(styles.InfoStyle.Render("  No tasks") + "\n")
		return content.String()
	}

	// Calculate dynamic title width
	dynamicTitleWidth := tableWidth - statusCol - priorityCol - dateCol - 12

	// Table header
	header := renderTableHeader(dynamicTitleWidth)
	content.WriteString(header + "\n")

	// Divider line
	divider := styles.TableDividerStyle.Render(strings.Repeat("─", tableWidth-4))
	content.WriteString(divider + "\n")

	// Table rows
	for i, task := range tasks {
		isSelected := isActiveSection && cursor == i
		row := renderTableRow(task, isSelected, dynamicTitleWidth)
		content.WriteString(row + "\n")
	}

	return content.String()
}

func renderTableHeader(titleWidth int) string {
	statusHeader := styles.TableHeaderStyle.Width(statusCol).Render("")
	titleHeader := styles.TableHeaderStyle.Width(titleWidth).Render("Title")
	priorityHeader := styles.TableHeaderStyle.Width(priorityCol).Render("Priority")
	dateHeader := styles.TableHeaderStyle.Width(dateCol).Render("Created")

	return lipgloss.JoinHorizontal(
		lipgloss.Top,
		statusHeader,
		titleHeader,
		priorityHeader,
		dateHeader,
	)
}

func renderTableRow(task domain.Task, selected bool, titleWidth int) string {
	// Status icon
	var statusIcon string
	if task.IsCompleted() {
		statusIcon = "✓"
	} else {
		statusIcon = "○"
	}

	// Priority display
	priorityText := formatPriority(task.Priority)

	// Date display
	dateText := formatDate(task.CreatedAt)

	// Title (truncate if needed)
	title := task.Title
	if len(title) > titleWidth-2 {
		title = title[:titleWidth-5] + "..."
	}

	// Choose style based on state
	var rowStyle lipgloss.Style
	if selected {
		rowStyle = styles.TableRowSelectedStyle
	} else if task.IsCompleted() {
		rowStyle = styles.TableRowCompletedStyle
	} else {
		rowStyle = styles.TableRowStyle
	}

	// Build the row
	statusCell := rowStyle.Width(statusCol).Render(statusIcon)
	titleCell := rowStyle.Width(titleWidth).Render(title)
	priorityCell := rowStyle.Width(priorityCol).Render(priorityText)
	dateCell := rowStyle.Width(dateCol).Render(dateText)

	return lipgloss.JoinHorizontal(
		lipgloss.Top,
		statusCell,
		titleCell,
		priorityCell,
		dateCell,
	)
}

func formatPriority(p domain.Priority) string {
	switch p {
	case domain.PriorityHigh:
		return "↑ High"
	case domain.PriorityMedium:
		return "→ Med"
	case domain.PriorityLow:
		return "↓ Low"
	default:
		return "  -"
	}
}

func formatDate(t time.Time) string {
	now := time.Now()
	diff := now.Sub(t)

	switch {
	case diff < 24*time.Hour:
		return "Today"
	case diff < 48*time.Hour:
		return "Yesterday"
	case diff < 7*24*time.Hour:
		return fmt.Sprintf("%dd ago", int(diff.Hours()/24))
	default:
		return t.Format("Jan 2")
	}
}
