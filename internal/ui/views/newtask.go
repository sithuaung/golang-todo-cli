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
	// Match list view width calculation
	contentWidth := max((width*2)/3, 90)

	var b strings.Builder

	b.WriteString(styles.SectionTitleStyle.Render("Create New Task"))
	b.WriteString("\n\n")

	// Title field
	titleLabel := styles.DetailLabelStyle.Render("Title")
	if currentField == 0 {
		titleLabel = styles.HelpKeyStyle.Render("Title")
	}
	b.WriteString(titleLabel)
	b.WriteString("\n")
	b.WriteString(titleInput.View())
	b.WriteString("\n\n")

	// Description field
	descLabel := styles.DetailLabelStyle.Render("Description")
	if currentField == 1 {
		descLabel = styles.HelpKeyStyle.Render("Description")
	}
	b.WriteString(descLabel)
	b.WriteString("\n")
	b.WriteString(descInput.View())
	b.WriteString("\n\n")

	// Priority field
	priorityLabel := styles.DetailLabelStyle.Render("Priority")
	if currentField == 2 {
		priorityLabel = styles.HelpKeyStyle.Render("Priority")
	}
	b.WriteString(priorityLabel)
	b.WriteString("\n")
	b.WriteString(renderPrioritySelector(priority, currentField == 2))
	b.WriteString("\n\n")

	// Divider
	b.WriteString(styles.TableDividerStyle.Render(strings.Repeat("─", contentWidth-8)))
	b.WriteString("\n\n")

	// Instructions
	if currentField == 2 {
		b.WriteString(styles.InfoStyle.Render("← → Change priority  |  Tab Switch fields  |  Enter Create  |  Esc Cancel"))
	} else {
		b.WriteString(styles.InfoStyle.Render("Tab Switch fields  |  Enter Next/Create  |  Esc Cancel"))
	}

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
				style = styles.PrioritySelectedStyle
			} else {
				style = style.Background(lipgloss.Color("240")).Foreground(lipgloss.Color("255"))
			}
		}
		parts = append(parts, style.Render(label))
	}

	return strings.Join(parts, " ")
}
