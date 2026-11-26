package llm

func negative[T ~int32 | ~int64](counts ...*T) bool {
	for _, n := range counts {
		if n != nil && *n < 0 {
			return true
		}
	}
	return false
}

// The int32 provider counters fit in int64 even when cache or reasoning tokens are added.
func sumCounts(counts ...*int32) *int64 {
	var total int64
	var found bool
	for _, n := range counts {
		if n != nil {
			found = true
			total += int64(*n)
		}
	}
	if !found {
		return nil
	}
	return &total
}
