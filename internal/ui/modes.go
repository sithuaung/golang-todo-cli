package ui

type InputMode int

const (
	NormalMode InputMode = iota
	CommandMode
	SearchMode
)

func (m InputMode) String() string {
	switch m {
	case NormalMode:
		return "NORMAL"
	case CommandMode:
		return "COMMAND"
	case SearchMode:
		return "SEARCH"
	default:
		return "UNKNOWN"
	}
}

type ViewType int

const (
	ListView ViewType = iota
	DetailView
	HelpView
	NewTaskView
	EditTaskView
)
