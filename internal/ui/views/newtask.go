package views

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	"github.com/charmbracelet/lipgloss"
	"github.com/sithuaung/gtd/internal/domain"
	"github.com/sithuaung/gtd/internal/ui/styles"
)

func RenderNewTaskView(titleInput textinput.Model, descInput textinput.Model, priority domain.Priority, currentField int, width int, height int) string {
	var b strings.Builder

	b.WriteString(styles.DetailTitleStyle.Render("Create New Task"))
	b.WriteString("\n\n")

	// Title field
	b.WriteString(styles.InputLabelStyle.Render("Title:"))
	b.WriteString("\n")
	titleStyle := styles.InputStyle
	if currentField == 0 {
		titleStyle = titleStyle.Bold(true).Foreground(lipgloss.Color("111"))
	}
	b.WriteString(titleStyle.Render(titleInput.View()))
	b.WriteString("\n\n")

	// Description field
	b.WriteString(styles.InputLabelStyle.Render("Description:"))
	b.WriteString("\n")
	descStyle := styles.InputStyle
	if currentField == 1 {
		descStyle = descStyle.Bold(true).Foreground(lipgloss.Color("111"))
	}
	b.WriteString(descStyle.Render(descInput.View()))
	b.WriteString("\n\n")

	// Priority field
	b.WriteString(styles.InputLabelStyle.Render("Priority:"))
	b.WriteString("\n")
	prioritySelector := renderPrioritySelector(priority, currentField == 2)
	b.WriteString(prioritySelector)
	b.WriteString("\n\n")

	// Instructions
	if currentField == 2 {
		b.WriteString(styles.InfoStyle.Render("←/→: Change priority | Tab: Switch fields | Enter: Create | Esc: Cancel"))
	} else {
		b.WriteString(styles.InfoStyle.Render("Tab: Switch fields | Enter: Next/Create | Esc: Cancel"))
	}

	content := styles.BorderStyle.Render(b.String())

	return lipgloss.Place(
		width,
		height,
		lipgloss.Center,
		lipgloss.Center,
		content,
	)
}

func renderPrioritySelector(selected domain.Priority, focused bool) string {
	var parts []string

	for _, p := range domain.AllPriorities {
		icon := p.Icon()
		if icon == "" {
			icon = "○"
		}
		label := fmt.Sprintf("%s %s", icon, p.String())

		style := lipgloss.NewStyle().Padding(0, 1)
		if p == selected {
			if focused {
				style = style.Background(lipgloss.Color("111")).Foreground(lipgloss.Color("0")).Bold(true)
			} else {
				style = style.Background(lipgloss.Color("240")).Foreground(lipgloss.Color("255"))
			}
		}
		parts = append(parts, style.Render(label))
	}

	return strings.Join(parts, " ")
}
