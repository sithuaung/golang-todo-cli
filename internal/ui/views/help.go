package views

import (
	"github.com/charmbracelet/lipgloss"
	"github.com/sithuaung/gtd/internal/ui/styles"
)

func RenderHelpView(helpContent string, width int, height int) string {
	content := styles.BorderStyle.Width(width - 4).Render(helpContent)

	return lipgloss.Place(
		width,
		height,
		lipgloss.Center,
		lipgloss.Center,
		content,
	)
}
