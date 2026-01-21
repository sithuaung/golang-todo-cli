package domain

import "sort"

// SortTasksByPriorityDesc orders tasks by priority (high -> low) while keeping
// the existing order for equal priorities.
func SortTasksByPriorityDesc(tasks []Task) {
	sort.SliceStable(tasks, func(i, j int) bool {
		return tasks[i].Priority > tasks[j].Priority
	})
}
