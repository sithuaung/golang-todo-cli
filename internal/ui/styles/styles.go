package styles

import "github.com/charmbracelet/lipgloss"

var (
	// Tokyo Night color palette
	primaryColor   = lipgloss.Color("111")  // Blue #7aa2f7
	secondaryColor = lipgloss.Color("141")  // Purple #bb9af7
	accentColor    = lipgloss.Color("117")  // Cyan #7dcfff
	successColor   = lipgloss.Color("150")  // Green #9ece6a
	warningColor   = lipgloss.Color("215")  // Orange #ff9e64
	errorColor     = lipgloss.Color("210")  // Red #f7768e
	mutedColor     = lipgloss.Color("243")  // Medium gray - visible but muted
	borderColor    = lipgloss.Color("237")  // Border gray

	// Base styles
	BaseStyle = lipgloss.NewStyle().
			Padding(0, 1)

	// Status bar
	StatusBarStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("189")).
			Background(lipgloss.Color("235")).
			Padding(0, 1)

	// Mode indicator
	ModeNormalStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("16")).
			Background(primaryColor).
			Padding(0, 1).
			Bold(true)

	ModeCommandStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("16")).
				Background(accentColor).
				Padding(0, 1).
				Bold(true)

	ModeSearchStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("16")).
			Background(secondaryColor).
			Padding(0, 1).
			Bold(true)

	// Task list styles
	TaskItemStyle = lipgloss.NewStyle().
			Padding(0, 2)

	TaskItemSelectedStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("16")).
				Background(primaryColor).
				Padding(0, 2).
				Bold(true)

	TaskCompletedStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("255")).
				Strikethrough(true)

	TaskTitleStyle = lipgloss.NewStyle().
			Bold(true)

	// Detail view styles
	DetailTitleStyle = lipgloss.NewStyle().
				Foreground(primaryColor).
				Bold(true).
				Underline(true).
				MarginBottom(1)

	DetailLabelStyle = lipgloss.NewStyle().
				Foreground(secondaryColor).
				Bold(true)

	DetailValueStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("189"))

	// Help view styles
	HelpTitleStyle = lipgloss.NewStyle().
			Foreground(primaryColor).
			Bold(true).
			Underline(true).
			MarginBottom(1)

	HelpKeyStyle = lipgloss.NewStyle().
			Foreground(accentColor).
			Bold(true)

	HelpDescStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("189"))

	// Border styles
	BorderStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(borderColor).
			Padding(1, 2)

	// Input styles
	InputStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("189"))

	InputLabelStyle = lipgloss.NewStyle().
			Foreground(secondaryColor).
			Bold(true)

	// Error/Success message styles
	ErrorStyle = lipgloss.NewStyle().
			Foreground(errorColor).
			Bold(true)

	SuccessStyle = lipgloss.NewStyle().
			Foreground(successColor).
			Bold(true)

	InfoStyle = lipgloss.NewStyle().
			Foreground(accentColor)

	// Priority styles
	PriorityNoneStyle = lipgloss.NewStyle().
				Foreground(mutedColor)

	PriorityLowStyle = lipgloss.NewStyle().
				Foreground(successColor)

	PriorityMediumStyle = lipgloss.NewStyle().
				Foreground(warningColor)

	PriorityHighStyle = lipgloss.NewStyle().
				Foreground(errorColor).
				Bold(true)

	PrioritySelectedStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("16")).
				Background(primaryColor).
				Padding(0, 1).
				Bold(true)

	PriorityUnselectedStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("189")).
				Padding(0, 1)

	// Table styles (Claude Code welcome screen style)
	TableHeaderStyle = lipgloss.NewStyle().
				Foreground(mutedColor).
				Bold(true).
				Padding(0, 1)

	TableRowStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("189")).
			Padding(0, 1)

	TableRowSelectedStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("16")).
				Background(primaryColor).
				Padding(0, 1).
				Bold(true)

	TableRowCompletedStyle = lipgloss.NewStyle().
				Foreground(mutedColor).
				Strikethrough(true).
				Padding(0, 1)

	TableDividerStyle = lipgloss.NewStyle().
				Foreground(borderColor)

	SectionTitleStyle = lipgloss.NewStyle().
				Foreground(primaryColor).
				Bold(true).
				MarginBottom(1)
)
