package smart_classification

func maxKey(m map[string]int32, fallback string) string {
	var bestKey string
	var maxVal int32
	hasPositive := false

	for k, v := range m {
		if v > 0 && (!hasPositive || v > maxVal) {
			maxVal = v
			bestKey = k
			hasPositive = true
		}
	}

	if !hasPositive {
		return fallback
	}

	return bestKey
}
