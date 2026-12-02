package utils

const (
	// DefaultPageLimit is applied when a requested limit is outside [1, MaxPageLimit].
	DefaultPageLimit = 20
	// MaxPageLimit caps the maximum number of rows returned per page.
	MaxPageLimit = 100
)

// NormalizePage clamps limit to [1, MaxPageLimit] (defaulting to DefaultPageLimit)
// and ensures offset is non-negative.
func NormalizePage(limit, offset int) (int, int) {
	if limit < 1 || limit > MaxPageLimit {
		limit = DefaultPageLimit
	}
	if offset < 0 {
		offset = 0
	}
	return limit, offset
}
