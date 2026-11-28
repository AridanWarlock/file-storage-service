package sliceutils

func Map[In, Out any](items []In, convert func(In) Out) []Out {
	result := make([]Out, len(items))
	for i, item := range items {
		result[i] = convert(item)
	}
	return result
}
