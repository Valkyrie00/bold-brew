package models

// SortMode represents how the package list is sorted.
type SortMode int

const (
	SortNone        SortMode = iota // No explicit sort (keeps the list's order); not part of the cycle
	SortByDownloads                 // Most downloaded first (the default in the normal list)
	SortByName                      // Alphabetical A-Z (the default in Brewfile mode)
	SortByType                      // Grouped by package type, then A-Z
)

func (s SortMode) String() string {
	switch s {
	case SortByDownloads:
		return "Downloads"
	case SortByName:
		return "Name"
	case SortByType:
		return "Type"
	default:
		return "None"
	}
}

// Next cycles Downloads → Name → Type → Downloads. "None" isn't in the cycle:
// the lists are already alphabetical, so it looked like Name.
func (s SortMode) Next() SortMode {
	switch s {
	case SortByDownloads:
		return SortByName
	case SortByName:
		return SortByType
	default:
		return SortByDownloads
	}
}
