package util

import "strings"

type SortTuple struct {
	Field     string
	Direction string
}

func SortString(sort *string) SortTuple {
	if sort == nil || *sort == "" {
		return SortTuple{
			Field:     "id",
			Direction: "asc",
		}
	}

	parts := strings.Split(*sort, " ")
	if len(parts) < 2 {
		return SortTuple{
			Field:     "id",
			Direction: "asc",
		}
	}

	return SortTuple{
		Field:     strings.ToLower(parts[0]),
		Direction: strings.ToLower(parts[1]),
	}
}
