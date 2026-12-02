package utils

import "strings"

// TrimLower trims surrounding whitespace and converts s to lowercase.
func TrimLower(s string) string {
	return strings.ToLower(strings.TrimSpace(s))
}

// TrimUpper trims surrounding whitespace and converts s to uppercase.
func TrimUpper(s string) string {
	return strings.ToUpper(strings.TrimSpace(s))
}

// IsBlank reports whether s is empty or contains only whitespace.
func IsBlank(s string) bool {
	return strings.TrimSpace(s) == ""
}

// FirstNonBlank returns the first element in values that is not blank, or "".
func FirstNonBlank(values ...string) string {
	for _, v := range values {
		if !IsBlank(v) {
			return v
		}
	}
	return ""
}
