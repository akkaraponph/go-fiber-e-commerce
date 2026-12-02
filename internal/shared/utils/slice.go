// Package utils provides framework-independent helpers shared across layers.
package utils

// MapSlice transforms each element of items using fn.
// It returns nil when items is nil.
func MapSlice[In, Out any](items []In, fn func(In) Out) []Out {
	if items == nil {
		return nil
	}
	out := make([]Out, len(items))
	for i, item := range items {
		out[i] = fn(item)
	}
	return out
}

// ConvertSlice transforms each element of items by passing its pointer to fn.
// It returns nil when items is nil.
func ConvertSlice[In, Out any](items []In, fn func(*In) Out) []Out {
	if items == nil {
		return nil
	}
	out := make([]Out, len(items))
	for i := range items {
		out[i] = fn(&items[i])
	}
	return out
}

// FilterSlice returns a new slice containing elements for which keep returns true.
// It returns nil when items is nil.
func FilterSlice[T any](items []T, keep func(T) bool) []T {
	if items == nil {
		return nil
	}
	out := make([]T, 0, len(items))
	for _, item := range items {
		if keep(item) {
			out = append(out, item)
		}
	}
	return out
}

// Contains reports whether target is present in items.
func Contains[T comparable](items []T, target T) bool {
	for _, item := range items {
		if item == target {
			return true
		}
	}
	return false
}
