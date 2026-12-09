package views

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/sithuaung/gtd/internal/domain"
	"github.com/sithuaung/gtd/internal/ui/styles"
)

func RenderDetailView(task *domain.Task, width int, height int) string {
	// Match list view width calculation
	contentWidth := max((width*2)/3, 90)

	if task == nil {
		return lipgloss.Place(
			width,
			height,
			lipgloss.Center,
			lipgloss.Center,
			styles.BorderStyle.
				Width(contentWidth).
				MarginTop(1).
				Render("No task selected"),
		)
	}

	var b strings.Builder

	// Title
	b.WriteString(styles.SectionTitleStyle.Render("Task Details"))
	b.WriteString("\n\n")

	// Task title
	b.WriteString(styles.DetailLabelStyle.Render("Title"))
	b.WriteString("\n")
	b.WriteString(styles.DetailValueStyle.Render(task.Title))
	b.WriteString("\n\n")

	// Status and Priority on same conceptual level
	b.WriteString(styles.DetailLabelStyle.Render("Status"))
	b.WriteString("\n")
	if task.IsCompleted() {
		b.WriteString(styles.SuccessStyle.Render("✓ " + string(task.Status)))
	} else {
		b.WriteString(styles.InfoStyle.Render("○ " + string(task.Status)))
	}
	b.WriteString("\n\n")

	// Priority
	b.WriteString(styles.DetailLabelStyle.Render("Priority"))
	b.WriteString("\n")
	priorityIcon := task.Priority.Icon()
	if priorityIcon != "" {
		b.WriteString(priorityIcon + " ")
	}
	b.WriteString(styles.DetailValueStyle.Render(task.Priority.String()))
	b.WriteString("\n\n")

	// Description
	if task.Description != "" {
		b.WriteString(styles.DetailLabelStyle.Render("Description"))
		b.WriteString("\n")
		b.WriteString(styles.DetailValueStyle.Render(task.Description))
		b.WriteString("\n\n")
	}

	// Timestamps section
	b.WriteString(styles.TableDividerStyle.Render(strings.Repeat("─", contentWidth-8)))
	b.WriteString("\n\n")

	b.WriteString(styles.DetailLabelStyle.Render("Created"))
	b.WriteString("  ")
	b.WriteString(styles.DetailValueStyle.Render(task.CreatedAt.Format("Jan 02, 2006 at 15:04")))
	b.WriteString("\n")

	if task.CompletedAt != nil {
		b.WriteString(styles.DetailLabelStyle.Render("Completed"))
		b.WriteString("  ")
		b.WriteString(styles.DetailValueStyle.Render(task.CompletedAt.Format("Jan 02, 2006 at 15:04")))
		b.WriteString("\n")
	}

	b.WriteString("\n")
	b.WriteString(styles.InfoStyle.Render("o Open link  |  Esc Back"))

	content := styles.BorderStyle.
		Width(contentWidth).
		MarginTop(1).
		Render(b.String())

	return lipgloss.Place(
		width,
		height,
		lipgloss.Center,
		lipgloss.Center,
		content,
	)
}
