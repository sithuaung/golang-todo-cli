package ui

type KeyMap struct {
	Quit        []string
	Help        []string
	MoveDown    []string
	MoveUp      []string
	Enter       []string
	Search      []string
	Command     []string
	Escape      []string
}

func DefaultKeyMap() KeyMap {
	return KeyMap{
		Quit:     []string{"q", "ctrl+c"},
		Help:     []string{"?"},
		MoveDown: []string{"j", "down"},
		MoveUp:   []string{"k", "up"},
		Enter:    []string{"enter"},
		Search:   []string{"/"},
		Command:  []string{":"},
		Escape:   []string{"esc"},
	}
}

func (k KeyMap) Contains(keyList []string, key string) bool {
	for _, k := range keyList {
		if k == key {
			return true
		}
	}
	return false
}
