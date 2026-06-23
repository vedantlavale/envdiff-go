package envdiff

import "sort"

type Change struct {
	Key   string
	Left  string
	Right string
}

type Diff struct {
	Added   []Change
	Removed []Change
	Changed []Change
}

func Compare(left, right Env) Diff {
	var diff Diff

	for key, leftValue := range left {
		rightValue, exists := right[key]
		if !exists {
			diff.Removed = append(diff.Removed, Change{Key: key, Left: leftValue})
			continue
		}

		if leftValue != rightValue {
			diff.Changed = append(diff.Changed, Change{
				Key:   key,
				Left:  leftValue,
				Right: rightValue,
			})
		}
	}

	for key, rightValue := range right {
		if _, exists := left[key]; !exists {
			diff.Added = append(diff.Added, Change{Key: key, Right: rightValue})
		}
	}

	sortChanges(diff.Added)
	sortChanges(diff.Removed)
	sortChanges(diff.Changed)

	return diff
}

func sortChanges(changes []Change) {
	sort.Slice(changes, func(i, j int) bool {
		return changes[i].Key < changes[j].Key
	})
}

func (d Diff) Empty() bool {
	return len(d.Added) == 0 && len(d.Removed) == 0 && len(d.Changed) == 0
}