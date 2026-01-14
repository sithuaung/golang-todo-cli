package views

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/sithuaung/gtd/internal/domain"
	"github.com/sithuaung/gtd/internal/ui/styles"
)

func RenderDetailView(task *domain.Task, width int, height int) string {
	if task == nil {
		return lipgloss.Place(
			width,
			height,
			lipgloss.Center,
			lipgloss.Center,
			"No task selected",
		)
	}

	var b strings.Builder

	// Title
	b.WriteString(styles.DetailTitleStyle.Render(task.Title))
	b.WriteString("\n\n")

	// Status
	b.WriteString(styles.DetailLabelStyle.Render("Status: "))
	statusText := string(task.Status)
	if task.IsCompleted() {
		statusText = styles.SuccessStyle.Render("✓ " + statusText)
	} else {
		statusText = styles.InfoStyle.Render("○ " + statusText)
	}
	b.WriteString(statusText)
	b.WriteString("\n\n")

	// Priority
	b.WriteString(styles.DetailLabelStyle.Render("Priority: "))
	priorityIcon := task.Priority.Icon()
	if priorityIcon != "" {
		b.WriteString(priorityIcon + " ")
	}
	b.WriteString(styles.DetailValueStyle.Render(task.Priority.String()))
	b.WriteString("\n\n")

	// Description
	if task.Description != "" {
		b.WriteString(styles.DetailLabelStyle.Render("Description:"))
		b.WriteString("\n")
		b.WriteString(styles.DetailValueStyle.Render(task.Description))
		b.WriteString("\n\n")
	}

	// Created at
	b.WriteString(styles.DetailLabelStyle.Render("Created: "))
	b.WriteString(styles.DetailValueStyle.Render(task.CreatedAt.Format("Jan 02, 2006 at 15:04")))
	b.WriteString("\n")

	// Completed at
	if task.CompletedAt != nil {
		b.WriteString(styles.DetailLabelStyle.Render("Completed: "))
		b.WriteString(styles.DetailValueStyle.Render(task.CompletedAt.Format("Jan 02, 2006 at 15:04")))
		b.WriteString("\n")
	}

	b.WriteString("\n")
	b.WriteString(styles.InfoStyle.Render("Press 'esc' to go back"))

	content := styles.BorderStyle.Render(b.String())

	return lipgloss.Place(
		width,
		height,
		lipgloss.Center,
		lipgloss.Center,
		content,
	)
}
